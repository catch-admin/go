import { toRaw } from 'vue'

type FormModel = Record<string, any>

const defaults = {
  removeEmptyString: true,
  removeEmptyArray: true,
  removeEmptyObject: true,
  removeEmptyRichText: true,
  keepZero: true,
  keepFalse: true
}

export type SanitizeOutputOptions = typeof defaults

function cloneValue(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(cloneValue)
  if (value && typeof value === 'object') {
    return Object.fromEntries(
      Object.entries(toRaw(value)).map(([key, item]) => [key, cloneValue(item)])
    )
  }
  return value
}

// 重置时保留当前对象的引用，每次从初始快照恢复独立的嵌套值。
export function createFormReset(initial: FormModel) {
  const snapshot = cloneValue(initial)
  return (model: FormModel) => {
    for (const key of Object.keys(model)) delete model[key]
    Object.assign(model, cloneValue(snapshot))
  }
}

function isRichTextEmpty(value: string) {
  if (/<(img|video|audio|iframe|embed|object)\b/i.test(value)) return false
  return (
    value
      .replace(/&nbsp;/gi, '')
      .replace(/<br\s*\/?>/gi, '')
      .replace(/<[^>]*>/g, '')
      .trim() === ''
  )
}

export function sanitizeFormOutput(
  model: FormModel,
  overrides?: Partial<SanitizeOutputOptions>
): FormModel {
  const options = { ...defaults, ...overrides }

  function sanitize(value: unknown): unknown {
    if (Array.isArray(value)) {
      const items = value.map(sanitize).filter((item) => item !== undefined)
      return options.removeEmptyArray && !items.length ? undefined : items
    }
    if (value && typeof value === 'object') {
      const fields: FormModel = {}
      for (const [key, item] of Object.entries(toRaw(value))) {
        const cleaned = sanitize(item)
        if (cleaned !== undefined) fields[key] = cleaned
      }
      return options.removeEmptyObject && !Object.keys(fields).length ? undefined : fields
    }
    if (typeof value === 'string') {
      if (options.removeEmptyString && !value.trim()) return undefined
      if (options.removeEmptyRichText && isRichTextEmpty(value)) return undefined
    }
    if (value === 0 && !options.keepZero) return undefined
    if (value === false && !options.keepFalse) return undefined
    return value ?? undefined
  }

  return (sanitize(model) ?? {}) as FormModel
}
