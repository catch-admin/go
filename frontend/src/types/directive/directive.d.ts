import type { ActionDirective, RippleDirective, HighlightDirective } from '@/directives'

declare module 'vue' {
  export interface GlobalDirectives {
    vAction: ActionDirective
    vRipple: RippleDirective
    vHighlight: HighlightDirective
  }
}
