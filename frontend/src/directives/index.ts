import type { App } from 'vue'
import { setupActionDirective, type ActionDirective } from './core/action'
import { setupHighlightDirective, type HighlightDirective } from './business/highlight'
import { setupRippleDirective, type RippleDirective } from './business/ripple'

export function setupGlobDirectives(app: App) {
  setupActionDirective(app) // 权限指令
  setupHighlightDirective(app) // 高亮指令
  setupRippleDirective(app) // 水波纹指令
}

export type { ActionDirective, HighlightDirective, RippleDirective }
