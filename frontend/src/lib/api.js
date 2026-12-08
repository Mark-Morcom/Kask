// Re-export the generated Wails bindings under service-shaped namespaces.
import * as GeneratedTaskService from '../../bindings/thoughtcompass/taskservice.js'
import { trackService } from './service-lifecycle.js'
export const TaskService = trackService(GeneratedTaskService)
export * as BackupService from '../../bindings/thoughtcompass/backupservice.js'
export * as NotificationService from '../../bindings/github.com/wailsapp/wails/v3/pkg/services/notifications/notificationservice.js'
