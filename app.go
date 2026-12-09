package main

import (
	"fmt"
	"strings"
	"time"

	"thoughtcompass/internal/db"
	"thoughtcompass/internal/tasks"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// TaskService is the Go service bound to the frontend. All methods are
// callable from JS as TaskService.<Method>.
type TaskService struct {
	svc    *tasks.Service
	window *application.WebviewWindow
}

func NewTaskService(svc *tasks.Service) *TaskService { return &TaskService{svc: svc} }

func (s *TaskService) Lists() ([]tasks.List, error) { return s.svc.Lists() }
func (s *TaskService) CreateList(name, description string) (tasks.List, error) {
	return s.svc.CreateList(name, description)
}
func (s *TaskService) RenameList(id int64, name string) error { return s.svc.RenameList(id, name) }
func (s *TaskService) DeleteList(id int64) error              { return s.svc.DeleteList(id) }
func (s *TaskService) ReorderLists(ids []int64) error         { return s.svc.ReorderLists(ids) }

func (s *TaskService) TasksIn(listID int64, parentID *int64) ([]tasks.Task, error) {
	return s.svc.TasksIn(listID, parentID)
}
func (s *TaskService) AllTasks() ([]tasks.Task, error)           { return s.svc.AllTasks() }
func (s *TaskService) Completed() ([]tasks.Task, error)          { return s.svc.Completed() }
func (s *TaskService) Detail(id int64) (tasks.TaskDetail, error) { return s.svc.Detail(id) }
func (s *TaskService) Search(q string) ([]tasks.SearchResult, error) {
	return s.svc.Search(q)
}
func (s *TaskService) TodayTasks() ([]tasks.Task, error) {
	return s.svc.DueOnOrBefore(todayStr(), false)
}
func (s *TaskService) OverdueTasks() ([]tasks.Task, error) {
	return s.svc.DueOnOrBefore(todayStr(), true)
}

// ---- cognitive support ----

func (s *TaskService) Home() (tasks.HomeData, error)    { return s.svc.Home() }
func (s *TaskService) SetCapacity(v string) error       { return s.svc.SetCapacity(v) }
func (s *TaskService) SetFocus(id int64, on bool) error { return s.svc.SetFocus(id, on) }
func (s *TaskService) SetFocusTaskID(id int64) error    { return s.svc.SetFocusTaskID(id) }
func (s *TaskService) QuickCapture(text string) (tasks.Task, error) {
	return s.svc.QuickCapture(text)
}
func (s *TaskService) Breakdown(parentID int64, steps []string) ([]tasks.Task, error) {
	return s.svc.Breakdown(parentID, steps)
}
func (s *TaskService) Settings() (map[string]string, error) { return s.svc.AllSettings() }
func (s *TaskService) SetSetting(k, v string) error         { return s.svc.SetSetting(k, v) }
func (s *TaskService) WorkspaceSession() (tasks.WorkspaceSession, error) {
	return s.svc.WorkspaceSession()
}
func (s *TaskService) SaveWorkspaceSession(payload string, revision int64) (int64, error) {
	return s.svc.SaveWorkspaceSession(payload, revision)
}
func (s *TaskService) Environments() ([]tasks.Environment, error) { return s.svc.Environments() }
func (s *TaskService) ActiveEnvironment() (string, error)         { return s.svc.ActiveEnvironment() }
func (s *TaskService) CreateEnvironment(name string) (tasks.Environment, error) {
	return s.svc.CreateEnvironment(name)
}
func (s *TaskService) CreateEnvironmentFromSession(name, payload string) (tasks.Environment, error) {
	return s.svc.CreateEnvironmentFromSession(name, payload)
}
func (s *TaskService) RenameEnvironment(id, previousName, name string) error {
	return s.svc.RenameEnvironment(id, previousName, name)
}
func (s *TaskService) ActivateEnvironment(id string, revision int64) error {
	return s.svc.ActivateEnvironment(id, revision)
}
func (s *TaskService) DeleteEnvironment(id string, revision int64) error {
	return s.svc.DeleteEnvironment(id, revision)
}
func (s *TaskService) EnvironmentSession(id string) (tasks.WorkspaceSession, error) {
	return s.svc.EnvironmentSession(id)
}
func (s *TaskService) SaveEnvironmentSession(id, payload string, revision int64) (int64, error) {
	return s.svc.SaveEnvironmentSession(id, payload, revision)
}
func (s *TaskService) EnvironmentHistory(id string) ([]tasks.EnvironmentSnapshot, error) {
	return s.svc.EnvironmentHistory(id)
}
func (s *TaskService) RestoreEnvironmentSession(id string, historyRevision, revision int64) (int64, error) {
	return s.svc.RestoreEnvironmentSession(id, historyRevision, revision)
}

// SetThemeMode adjusts the native window background to match the UI theme.
func (s *TaskService) SetThemeMode(dark bool) {
	if s.window == nil {
		return
	}
	if dark {
		s.window.SetBackgroundColour(application.NewRGB(28, 27, 25))
	} else {
		s.window.SetBackgroundColour(application.NewRGB(250, 250, 248))
	}
}
func (s *TaskService) RestoreTask(id int64) error { return s.svc.RestoreDeleted(id) }

// ---- kanban ----

func (s *TaskService) Board(listID, parentID int64) ([]tasks.Milestone, error) {
	var l, p *int64
	if listID > 0 {
		l = &listID
	}
	if parentID > 0 {
		p = &parentID
	}
	return s.svc.Board(l, p)
}
func (s *TaskService) Milestones() ([]tasks.Milestone, error) { return s.svc.Milestones() }
func (s *TaskService) SetMilestone(id, milestoneID int64) error {
	return s.svc.SetMilestone(id, milestoneID)
}
func (s *TaskService) CreateMilestone(name string) (tasks.Milestone, error) {
	return s.svc.CreateMilestone(name)
}
func (s *TaskService) RenameMilestone(id int64, name string) error {
	return s.svc.RenameMilestone(id, name)
}
func (s *TaskService) ReorderMilestones(ids []int64) error {
	return s.svc.ReorderMilestones(ids)
}
func (s *TaskService) DeleteMilestone(id int64) error { return s.svc.DeleteMilestone(id) }
func (s *TaskService) WIPCount() (int, error)         { return s.svc.WIPCount() }

// ---- dates & dependencies ----

// SetDates updates a task's planned start/finish (empty string clears).
func (s *TaskService) SetDates(id int64, start, finish string) error {
	var sp, fp *string
	if strings.TrimSpace(start) != "" {
		sp = &start
	}
	if strings.TrimSpace(finish) != "" {
		fp = &finish
	}
	return s.svc.SetDates(id, sp, fp)
}
func (s *TaskService) SetGanttMilestone(id int64, on bool) error {
	return s.svc.SetGanttMilestone(id, on)
}
func (s *TaskService) AddDependency(taskID, depID int64) error {
	return s.svc.AddDependency(taskID, depID)
}
func (s *TaskService) RemoveDependency(taskID, depID int64) error {
	return s.svc.RemoveDependency(taskID, depID)
}
func (s *TaskService) Dependencies(taskID int64) ([]tasks.Task, error) {
	return s.svc.Dependencies(taskID)
}
func (s *TaskService) CalendarEntries(from, to string) ([]tasks.Task, error) {
	return s.svc.CalendarEntries(from, to)
}
func (s *TaskService) Gantt(listID int64) (tasks.GanttView, error) {
	var l *int64
	if listID > 0 {
		l = &listID
	}
	return s.svc.Gantt(l)
}
func (s *TaskService) Activity(listID int64) ([]tasks.ActivityRow, error) {
	var l *int64
	if listID > 0 {
		l = &listID
	}
	return s.svc.Activity(l)
}
func (s *TaskService) PostponeTask(id int64, days int) error {
	return s.svc.PostponeTask(id, days)
}

func (s *TaskService) CreateTask(listID int64, parentID *int64, title string) (tasks.Task, error) {
	return s.svc.CreateTask(listID, parentID, title)
}
func (s *TaskService) UpdateTask(id int64, title, description string, dueDate *string, priority int) error {
	return s.svc.UpdateTask(id, title, description, dueDate, tasks.Priority(priority))
}
func (s *TaskService) CompleteTask(id int64) error { return s.svc.CompleteTask(id) }
func (s *TaskService) ReopenTask(id int64) error   { return s.svc.ReopenTask(id) }
func (s *TaskService) DeleteTask(id int64) error   { return s.svc.DeleteTask(id) }
func (s *TaskService) MoveTask(id, listID int64, parentID *int64, index int) error {
	return s.svc.MoveTask(id, listID, parentID, index)
}
func (s *TaskService) ReorderTasks(listID int64, parentID *int64, ids []int64) error {
	return s.svc.ReorderTasks(listID, parentID, ids)
}

func todayStr() string { return time.Now().Format("2006-01-02") }

// BackupService exposes local backup/restore with native file dialogs.
type BackupService struct {
	db  *db.DB
	app *application.App
}

func NewBackupService(d *db.DB, app *application.App) *BackupService {
	return &BackupService{db: d, app: app}
}

// DatabasePath returns the location of tasks.db for display in settings.
func (b *BackupService) DatabasePath() string { return b.db.Path() }

// CreateBackup shows a save dialog and writes a consistent backup.
// Returns the written path, or "" if the user cancelled.
func (b *BackupService) CreateBackup() (string, error) {
	path, err := b.app.Dialog.SaveFile().
		SetMessage("Choose a location for the tasks backup").
		SetFilename(fmt.Sprintf("thoughtcompass-backup-%s.db", time.Now().Format("2006-01-02-150405"))).
		AddFilter("SQLite database", "*.db").
		CanCreateDirectories(true).
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if err := b.db.BackupTo(path); err != nil {
		return "", err
	}
	return path, nil
}

// RestoreBackup shows an open dialog, validates the file, takes a safety
// backup of the current database, and restores. Returns "" on cancel.
func (b *BackupService) RestoreBackup() (string, error) {
	path, err := b.app.Dialog.OpenFile().
		SetTitle("Restore tasks database").
		AddFilter("SQLite database", "*.db;*.db-pre-backup;*.backup").
		PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if err := b.db.Restore(path); err != nil {
		return "", fmt.Errorf("restore failed: %w", err)
	}
	return path, nil
}
