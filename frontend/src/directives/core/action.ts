import { watch, type App, type Directive, type DirectiveBinding, type WatchStopHandle } from 'vue'
import { useAction } from '@/hooks/core/useAction'

export type ActionDirective = Directive<HTMLElement, string>

const watchers = new WeakMap<HTMLElement, WatchStopHandle>()

function watchAction(el: HTMLElement, { value }: DirectiveBinding<string>) {
  const { hasAction } = useAction()
  watchers.set(
    el,
    watch(
      () => hasAction(value),
      (allowed) => el.toggleAttribute('data-action-denied', !allowed),
      { immediate: true }
    )
  )
}

const actionDirective: ActionDirective = {
  beforeMount: watchAction,
  updated(el, binding) {
    if (binding.value !== binding.oldValue) {
      watchers.get(el)?.()
      watchAction(el, binding)
    }
  },
  beforeUnmount(el) {
    watchers.get(el)?.()
    watchers.delete(el)
  }
}

export function setupActionDirective(app: App): void {
  app.directive('action', actionDirective)
}
