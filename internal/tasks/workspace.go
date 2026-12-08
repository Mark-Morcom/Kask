package tasks

import (
	"encoding/json"
	"errors"
)

type WorkspaceSession struct {
	Payload  string `json:"payload"`
	Revision int64  `json:"revision"`
}

func (s *Service) WorkspaceSession() (WorkspaceSession, error) {
	var session WorkspaceSession
	err := s.db.DB().QueryRowContext(s.ctx(), `SELECT payload,revision FROM workspace_sessions WHERE workspace_id='everything'`).Scan(&session.Payload, &session.Revision)
	return session, err
}

func (s *Service) SaveWorkspaceSession(payload string, revision int64) (int64, error) {
	if len(payload) > 262144 || revision < 0 {
		return 0, errors.New("invalid workspace session size or revision")
	}
	var header struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal([]byte(payload), &header); err != nil {
		return 0, err
	}
	if header.Version == 2 {
		if err := validateEditorSession(payload); err != nil {
			return 0, err
		}
		return s.writeWorkspaceSession(payload, revision)
	}
	var state struct {
		Version int `json:"version"`
		Sidebar struct {
			Visible *bool `json:"visible"`
			Width   int   `json:"width"`
		} `json:"sidebar"`
		Editor struct {
			ID      string `json:"id"`
			GroupID string `json:"groupId"`
			Kind    string `json:"kind"`
			ListID  *int64 `json:"listID"`
			Mode    string `json:"mode"`
		} `json:"editor"`
	}
	if err := json.Unmarshal([]byte(payload), &state); err != nil {
		return 0, err
	}
	if state.Version != 1 || state.Sidebar.Visible == nil || state.Sidebar.Width < 200 || state.Sidebar.Width > 360 || state.Editor.ID != "main-editor" || state.Editor.GroupID != "main" || state.Editor.ListID == nil || *state.Editor.ListID < 0 || (state.Editor.Kind == "list" && *state.Editor.ListID == 0) {
		return 0, errors.New("unsupported workspace session")
	}
	switch state.Editor.Kind {
	case "home", "dashboard", "list", "all", "today", "completed", "search", "settings", "board", "calendar", "gantt":
	default:
		return 0, errors.New("unknown editor kind")
	}
	if state.Editor.Mode != "planned" && state.Editor.Mode != "activity" {
		return 0, errors.New("unknown timeline mode")
	}
	return s.writeWorkspaceSession(payload, revision)
}

func (s *Service) writeWorkspaceSession(payload string, revision int64) (int64, error) {
	res, err := s.db.DB().ExecContext(s.ctx(), `UPDATE workspace_sessions SET payload=?,revision=revision+1,updated_at=? WHERE workspace_id='everything' AND revision=?`, payload, now(), revision)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return 0, errors.New("workspace session changed elsewhere; reload before saving")
	}
	return revision + 1, nil
}
