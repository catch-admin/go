<script setup lang="ts">
  import { $t, formatMenuTitle } from '@/locales'
  import {
    computed,
    nextTick,
    onBeforeUnmount,
    reactive,
    shallowRef,
    useTemplateRef,
    watch
  } from 'vue'
  import {
    ElButton,
    ElDrawer,
    ElForm,
    ElFormItem,
    ElInput,
    ElMessageBox,
    ElOption,
    ElSelect,
    ElSwitch,
    type FormInstance
  } from 'element-plus'
  import {
    bucketError,
    checkErrors,
    checkStorage,
    providerFields,
    providerLabel,
    regionLabel,
    saveStorage,
    type Action,
    type Provider,
    type StorageRow
  } from './storage'
  import { HttpError } from '@/utils/http/error'
  import ProviderIcon from './provider-icon.vue'

  const props = defineProps<{
    action: Action
    row?: StorageRow
    rows: StorageRow[]
    providers: Provider[]
    defaultId: number
    canCheck: boolean
    canDirect: boolean
    canStatus: boolean
  }>()
  const emit = defineEmits<{ update: [action: Action]; refresh: []; closed: [] }>()
  const titles = computed(() => ({
    create: $t('system.navigation.add_storage'),
    edit: $t('system.navigation.edit_storage'),
    check: $t('system.storage.check'),
    enable: $t('system.storage.enable'),
    disable: $t('system.storage.disable')
  }))
  const editing = props.action === 'create' || props.action === 'edit'
  const visible = shallowRef(true)
  const draft = reactive<StorageRow & { access_key: string; secret: string }>({
    access_key: '',
    secret: '',
    ...(props.row ?? {
      id: 0,
      code: '',
      name: '',
      provider: props.providers[0].code,
      region: props.providers[0].regions[0]?.code ?? '',
      bucket: '',
      is_public: false,
      direct: false,
      enabled: true,
      version: 0,
      default: false,
      checked_at: null,
      passed: false
    })
  })
  const local = computed(() => draft.provider === 'local')
  const vendor = computed(() => props.providers.find((p) => p.code === draft.provider))
  const fields = computed(() => providerFields(draft.provider))
  const region = computed(() => vendor.value?.regions.find((r) => r.code === draft.region))
  const form = useTemplateRef<FormInstance>('form')
  const rotate = shallowRef(false)
  const result = shallowRef('')
  const checked = computed(() => result.value === 'passed')
  const checkId = shallowRef('')
  const saving = shallowRef(false)
  const running = shallowRef(false)
  const busy = computed(() => running.value || saving.value)
  const output = useTemplateRef<HTMLElement>('output')
  const allowed = computed(() => props.canCheck && (!draft.direct || props.canDirect))
  function invalidate() {
    checkId.value = ''
    result.value = ''
  }
  function clearSecrets() {
    draft.access_key = ''
    draft.secret = ''
    invalidate()
  }
  onBeforeUnmount(clearSecrets)
  watch(draft, invalidate, { flush: 'sync' })
  watch(rotate, clearSecrets, { flush: 'sync' })

  function choose(provider: Provider) {
    if (draft.provider === provider.code) return
    draft.provider = provider.code
    draft.region = provider.regions[0]?.code ?? ''
    draft.bucket = ''
    draft.direct = false
    clearSecrets()
    form.value?.clearValidate(['bucket', 'access_key', 'secret'])
  }
  function validateName() {
    if (!draft.name.trim()) return new Error($t('system.storage.enter_name'))
    return props.rows.some((row) => row.id !== draft.id && row.name === draft.name.trim())
      ? new Error($t('system.storage.name_in_use'))
      : true
  }
  function validateBucket() {
    const error = bucketError(draft, props.rows)
    return error ? new Error(error) : true
  }

  function refreshConflict(error: unknown) {
    if (error instanceof HttpError && error.code === 409) {
      emit('refresh')
      visible.value = false
    }
  }

  async function runCheck() {
    if (props.action === 'disable' || !allowed.value || busy.value) return
    if (editing && !(await form.value?.validate().catch(() => false))) return
    if (busy.value || !visible.value) return
    invalidate()
    running.value = true
    try {
      const credentials =
        !local.value && (!props.row || rotate.value)
          ? { access_key: draft.access_key, secret: draft.secret }
          : undefined
      const response = await checkStorage(props.action, draft, credentials)
      if (!visible.value) return
      checkId.value = response.check_id
      result.value = response.result ?? 'failed'
      if (props.action === 'check') emit('update', 'check')
    } catch (error) {
      refreshConflict(error)
    } finally {
      running.value = false
      await nextTick()
      output.value?.scrollIntoView({ block: 'nearest' })
    }
  }
  async function persist(action: Exclude<Action, 'check'>) {
    if (busy.value) return
    saving.value = true
    try {
      await saveStorage(action, draft, checkId.value)
      emit('update', action)
      visible.value = false
    } catch (error) {
      invalidate()
      refreshConflict(error)
    } finally {
      saving.value = false
    }
  }
  function save() {
    if (props.action === 'check' || !checked.value || !checkId.value || !allowed.value) return
    return persist(props.action)
  }
  async function disable() {
    if (!props.canStatus || !draft.enabled || draft.id === props.defaultId || !props.row) return
    const ok = await ElMessageBox.confirm(
      $t('system.storage.disable_hint', { name: props.row.name }),
      $t('system.storage.confirm_disable'),
      {
        confirmButtonText: $t('system.storage.disable_action'),
        cancelButtonText: $t('system.ui.cancel'),
        type: 'warning'
      }
    ).catch(() => false)
    if (!ok) return
    await persist('disable')
  }
</script>

<template>
  <ElDrawer
    v-model="visible"
    :title="titles[action]"
    size="min(560px, 100vw)"
    append-to-body
    class="storage-drawer"
    :close-on-click-modal="!busy"
    :close-on-press-escape="!busy"
    :show-close="!busy"
    @close="clearSecrets"
    @closed="emit('closed')"
  >
    <div v-if="row" class="summary">
      <ProviderIcon :provider="draft.provider" />
      <div
        ><strong>{{ row.name }}</strong
        ><p
          >{{ providerLabel(row.provider, providers) }} · {{ row.bucket || row.code }} ·
          {{ regionLabel(row, providers) }}</p
        ></div
      >
    </div>
    <ElForm
      v-if="editing && vendor"
      ref="form"
      :model="draft"
      label-position="top"
      :disabled="busy"
      :validate-on-rule-change="false"
      @submit.prevent
    >
      <ElFormItem v-if="!row" :label="$t('system.storage.provider')">
        <div class="vendors">
          <button
            v-for="provider in providers"
            :key="provider.code"
            type="button"
            :aria-pressed="draft.provider === provider.code"
            :disabled="busy"
            @click="choose(provider)"
          >
            <ProviderIcon :provider="provider.code" />{{ formatMenuTitle(provider.name) }}
          </button>
        </div>
      </ElFormItem>
      <ElFormItem
        :label="$t('system.storage.name')"
        prop="name"
        :rules="{ required: true, validator: validateName, trigger: 'blur' }"
      >
        <ElInput
          v-model="draft.name"
          :placeholder="$t('system.storage.example')"
          maxlength="64"
          show-word-limit
        />
      </ElFormItem>
      <div v-if="!local" class="fields">
        <ElFormItem :label="$t('system.storage.region')" prop="region" required>
          <ElSelect
            v-model="draft.region"
            :disabled="busy || !!row"
            :aria-label="$t('system.storage.region')"
          >
            <ElOption
              v-for="{ name, code } in vendor.regions"
              :key="code"
              :label="formatMenuTitle(name)"
              :value="code"
            />
          </ElSelect>
        </ElFormItem>
        <ElFormItem
          :label="fields.bucketLabel"
          prop="bucket"
          :rules="{ required: true, validator: validateBucket, trigger: 'blur' }"
        >
          <ElInput
            v-model.trim="draft.bucket"
            :placeholder="fields.example"
            :disabled="busy || !!row"
            maxlength="63"
          />
        </ElFormItem>
      </div>
      <p v-if="!local" class="endpoint"
        >{{ $t('system.storage.endpoint') }}
        <code>{{ region?.endpoint ?? $t('system.storage.region_unavailable') }}</code></p
      >
      <p v-if="!local && row">{{ $t('system.storage.new_required') }}</p>
      <section v-if="!local">
        <div class="apart">
          <h3>{{ $t('system.storage.credentials') }}</h3>
          <ElButton v-if="row" link type="primary" :disabled="busy" @click="rotate = !rotate">{{
            rotate ? $t('system.storage.keep') : $t('system.storage.replace')
          }}</ElButton>
        </div>
        <template v-if="!row || rotate">
          <div class="fields keys">
            <ElFormItem
              :label="fields.credentials[0]"
              prop="access_key"
              :rules="{
                required: true,
                message: $t('system.storage.enter_key', { key: fields.credentials[0] }),
                trigger: 'blur'
              }"
            >
              <ElInput
                v-model.trim="draft.access_key"
                type="password"
                autocomplete="new-password"
                show-password
                maxlength="256"
              />
            </ElFormItem>
            <ElFormItem
              :label="fields.credentials[1]"
              prop="secret"
              :rules="{
                required: true,
                message: $t('system.storage.enter_key', { key: fields.credentials[1] }),
                trigger: 'blur'
              }"
            >
              <ElInput
                v-model.trim="draft.secret"
                type="password"
                autocomplete="new-password"
                show-password
                maxlength="512"
              />
            </ElFormItem>
          </div>
        </template>
        <p v-else>{{ $t('system.storage.configured') }}</p>
      </section>
      <section class="apart">
        <div>
          <h3>{{ $t('system.storage.access') }}</h3>
          <template v-if="local">
            <p
              >storage/app/{{ draft.is_public ? 'public' : 'private' }}/{{
                draft.code || $t('system.storage.auto_code')
              }}/</p
            >
            <p>{{
              draft.is_public ? $t('system.storage.public_hint') : $t('system.storage.private_hint')
            }}</p>
            <p>{{ $t('system.storage.locked') }}</p>
          </template>
          <p v-else>{{ $t('system.storage.visibility') }}</p>
        </div>
        <strong v-if="local && row">{{
          row.is_public ? $t('system.storage.public') : $t('system.storage.private')
        }}</strong>
        <ElSwitch v-else v-model="draft.is_public" :aria-label="$t('system.storage.access')" />
      </section>
      <section v-if="!local" class="apart">
        <div
          ><h3>{{ $t('system.storage.direct') }}</h3
          ><p>{{ $t('system.storage.direct_hint') }}</p></div
        >
        <ElSwitch
          v-model="draft.direct"
          :aria-label="$t('system.storage.direct')"
          :disabled="busy || (!canDirect && !draft.direct)"
        />
      </section>
    </ElForm>

    <section v-if="action !== 'disable' && allowed && (!editing || running || result)">
      <div ref="output" role="status" aria-live="polite">
        <h3>{{ $t('system.storage.test') }}</h3>
        <p v-if="running">{{ $t('system.storage.checking') }}</p>
        <p v-else-if="checked" class="pass">{{ $t('system.storage.passed') }}</p>
        <p v-else-if="result" class="fail">{{
          checkErrors[result] ?? $t('system.storage.failed')
        }}</p>
        <p v-else>{{
          draft.direct ? $t('system.storage.direct_permissions') : $t('system.storage.permissions')
        }}</p>
      </div>
    </section>
    <p v-else-if="editing && !allowed">{{ $t('system.storage.permission_hint') }}</p>
    <section v-if="row && (action === 'edit' || action === 'disable')" class="apart">
      <p v-if="row.id === defaultId">{{ $t('system.storage.switch_first') }}</p>
      <p v-else-if="!row.enabled">{{ $t('system.storage.still_disabled') }}</p>
      <template v-else>
        <p>{{ $t('system.storage.keep_access') }}</p>
        <ElButton v-if="canStatus" link type="danger" :disabled="busy" @click="disable">{{
          $t('system.storage.disable')
        }}</ElButton>
      </template>
    </section>
    <template #footer>
      <div class="buttons">
        <ElButton
          v-if="action !== 'disable' && allowed"
          :loading="running"
          :disabled="saving"
          :type="editing || checked ? 'default' : 'primary'"
          @click="runCheck"
        >
          {{ result ? $t('system.storage.retry') : $t('system.storage.check') }}
        </ElButton>
        <div>
          <ElButton :disabled="busy" @click="visible = false">{{
            action === 'check' && checked ? $t('system.ui.done') : $t('system.ui.cancel')
          }}</ElButton>
          <ElButton
            v-if="editing || action === 'enable'"
            type="primary"
            :disabled="!checked || busy || !allowed"
            :loading="saving"
            @click="save"
          >
            {{
              action === 'enable'
                ? $t('system.storage.enable_action')
                : row
                  ? $t('system.ui.save_changes')
                  : $t('system.navigation.save_settings')
            }}
          </ElButton>
        </div>
      </div>
    </template>
  </ElDrawer>
</template>

<style scoped>
  :global(.storage-drawer .el-drawer__header) {
    margin-bottom: 0;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }
  :global(.storage-drawer .el-drawer__footer) {
    padding-top: 14px;
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .apart,
  .summary,
  .buttons,
  .vendors button {
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .apart,
  .buttons {
    justify-content: space-between;
  }
  .summary {
    margin-bottom: 20px;
    overflow-wrap: anywhere;
  }
  .summary svg {
    font-size: 28px;
  }
  h3,
  strong {
    font-weight: 600;
    font-size: 14px;
    color: var(--el-text-color-primary);
  }
  p {
    font-size: 13px;
    line-height: 1.65;
    color: var(--el-text-color-secondary);
    margin: 6px 0 0;
    overflow-wrap: anywhere;
  }
  section {
    border-top: 1px solid var(--el-border-color-lighter);
    padding: 18px 0;
  }
  .vendors,
  .fields {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0 16px;
    width: 100%;
  }
  .vendors {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
  }
  .vendors button {
    justify-content: center;
    gap: 7px;
    cursor: pointer;
    border: 1px solid var(--el-border-color);
    border-radius: var(--el-border-radius-base);
    min-height: 48px;
    font-size: 14px;
    color: var(--el-text-color-regular);
  }
  .vendors svg {
    font-size: 20px;
  }
  .vendors button[aria-pressed='true'] {
    border-color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
    color: var(--el-color-primary);
  }
  .vendors button:hover {
    border-color: var(--el-color-primary);
  }
  .endpoint {
    margin: 0 0 16px;
  }
  .keys {
    margin-top: 12px;
  }
  .keys :deep(.el-form-item) {
    margin-bottom: 0;
  }
  .fail {
    color: var(--el-color-danger);
  }
  .pass {
    color: var(--el-color-success);
  }
  .buttons {
    flex-wrap: wrap;
  }
  @media (max-width: 520px) {
    .fields {
      grid-template-columns: 1fr;
    }
    .keys {
      row-gap: 10px;
    }
    .vendors button {
      flex-direction: column;
      padding: 10px 0 6px;
      gap: 3px;
      font-size: 12px;
      line-height: 1.6;
    }
    .vendors {
      gap: 6px;
    }
  }
</style>
