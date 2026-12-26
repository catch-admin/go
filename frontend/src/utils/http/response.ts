import { $t } from '@/locales'
export function assertPage(page: unknown): asserts page is Api.Common.Page<unknown> {
  if (
    !page ||
    typeof page !== 'object' ||
    !('data' in page) ||
    !Array.isArray(page.data) ||
    !('current' in page) ||
    !integerAtLeast(page.current, 1) ||
    !('size' in page) ||
    !integerAtLeast(page.size, 1) ||
    !('total' in page) ||
    !integerAtLeast(page.total, 0)
  ) {
    throw new Error($t('common.invalidPage'))
  }
}

function integerAtLeast(value: unknown, min: number) {
  return typeof value === 'number' && Number.isSafeInteger(value) && value >= min
}
