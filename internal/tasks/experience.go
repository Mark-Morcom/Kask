package tasks

import (
	"database/sql"
	"encoding/json"
	"errors"
)

// Experience modes are presentation-only: focus | guided | studio.
// They own no task data — only per-experience presentation config.
var experienceIDs = map[string]bool{"focus": true, "guided": true, "studio": true}

type ExperienceSession struct {
	Payload  string `json:"payload"`
	Revision int64  `json:"revision"`
}

type ExperienceSnapshot struct {
	Payload   string `json:"payload"`
	Revision  int64  `json:"revision"`
	UpdatedAt int64  `json:"updatedAt"`
}

// validateExperienceSession enforces the same payload rules as workspace
// sessions: bounded size, JSON with a version header matching its shell.
func validateExperienceSession(id, payload string, revision int64) error {
	if len(payload) > 262144 || revision < 0 {
		return errors.New("invalid experience session size or revision")
	}
	var header struct {
		Version    int    `json:"version"`
		Experience string `json:"experience"`
	}
	if err := json.Unmarshal([]byte(payload), &header); err != nil {
		return errors.New("invalid experience session payload")
	}
	if header.Version != 1 || header.Experience != id {
		return errors.New("unsupported experience session")
	}
	return nil
}

// ActiveExperience returns the selected experience id (default studio).
func (s *Service) ActiveExperience() (string, error) {
	var id string
	err := s.db.DB().QueryRowContext(s.ctx(),
		`SELECT COALESCE((SELECT value FROM settings WHERE key='active_experience' AND value IN ('focus','guided','studio')),'studio')`).Scan(&id)
	return id, err
}

func (s *Service) SetActiveExperience(id string) error {
	if !experienceIDs[id] {
		return errors.New("unknown experience")
	}
	return s.db.Tx(s.ctx(), func(tx *sql.Tx) error {
		var current string
		if err := tx.QueryRow(`SELECT COALESCE((SELECT value FROM settings WHERE key='active_experience'),'studio')`).Scan(&current); err != nil {
			return err
		}
		if current != id {
			// Switching must not silently drop an unsaved snapshot — caller
			// saves the source first, so activation just records the choice.
			if _, err := tx.Exec(`INSERT INTO settings(key,value,updated_at) VALUES('active_experience',?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at=excluded.updated_at`, id, now()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) ExperienceState(id string) (ExperienceSession, error) {
	var session ExperienceSession
	if !experienceIDs[id] {
		return session, errors.New("unknown experience")
	}
	err := s.db.DB().QueryRowContext(s.ctx(), `SELECT payload,revision FROM experience_sessions WHERE experience=?`, id).Scan(&session.Payload, &session.Revision)
	return session, err
}

func (s *Service) SaveExperienceState(id, payload string, revision int64) (int64, error) {
	if err := validateExperienceSession(id, payload, revision); err != nil {
		return 0, err
	}
	err := s.db.Tx(s.ctx(), func(tx *sql.Tx) error {
		var previous string
		var current, updatedAt int64
		if err := tx.QueryRow(`SELECT payload,revision,updated_at FROM experience_sessions WHERE experience=?`, id).Scan(&previous, &current, &updatedAt); err != nil {
			return err
		}
		if current != revision {
			return errors.New("experience state changed elsewhere; reload before saving")
		}
		if previous != "" && previous != payload && validateExperienceSession(id, previous, current) == nil {
			if _, err := tx.Exec(`INSERT INTO experience_session_history(experience,revision,payload,updated_at) VALUES(?,?,?,?)`, id, current, previous, updatedAt); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE experience_sessions SET payload=?,revision=revision+1,updated_at=? WHERE experience=?`, payload, now(), id); err != nil {
			return err
		}
		_, err := tx.Exec(`DELETE FROM experience_session_history WHERE experience=? AND revision NOT IN (SELECT revision FROM experience_session_history WHERE experience=? ORDER BY revision DESC LIMIT 5)`, id, id)
		return err
	})
	if err != nil {
		return 0, err
	}
	return revision + 1, nil
}

func (s *Service) ExperienceHistory(id string) ([]ExperienceSnapshot, error) {
	if _, err := s.ExperienceState(id); err != nil {
		return nil, err
	}
	rows, err := s.db.DB().QueryContext(s.ctx(), `SELECT payload,revision,updated_at FROM experience_session_history WHERE experience=? ORDER BY revision DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExperienceSnapshot{}
	for rows.Next() {
		var snapshot ExperienceSnapshot
		if err := rows.Scan(&snapshot.Payload, &snapshot.Revision, &snapshot.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, snapshot)
	}
	return out, rows.Err()
}

func (s *Service) RestoreExperienceState(id string, historyRevision, revision int64) (int64, error) {
	var payload string
	if err := s.db.DB().QueryRowContext(s.ctx(), `SELECT payload FROM experience_session_history WHERE experience=? AND revision=?`, id, historyRevision).Scan(&payload); err != nil {
		return 0, err
	}
	return s.SaveExperienceState(id, payload, revision)
}
