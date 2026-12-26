import './editor.css'

export const editorFormProps = {
  class: 'admin-editor-form min-w-0 p-0!',
  span: 24,
  gutter: 20,
  labelPosition: 'top',
  showReset: false,
  showSubmit: false,
  nativeSubmit: true,
  validateOnRuleChange: false,
  scrollToError: true
} as const

// 保留输入法确认、文本域换行和按钮的键盘操作。
export function preventImplicitSubmit(event: KeyboardEvent) {
  if (!event.isComposing && event.target instanceof HTMLInputElement) event.preventDefault()
}
