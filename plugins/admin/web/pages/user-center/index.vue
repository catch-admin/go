<script setup lang="ts">
  import { computed, onActivated, watch } from 'vue'
  import { ElButton, ElCard, ElEmpty, ElSkeleton, ElTag } from 'element-plus'
  import AppConfig from '@/config'
  import defaultAvatar from '@imgs/user/avatar.webp'
  import SvgIcon from '@/components/core/base/svg-icon/index.vue'
  import { useAsyncList } from '@/hooks/core/useAsyncList'
  import { useUserStore } from '@/store/modules/user'
  import { getProfile, type UserProfile } from '../../api'
  import ProfileForm from './profile.vue'
  import PasswordForm from './password.vue'
  import LoginRecords from './login-records.vue'

  defineOptions({ name: 'UserCenter' })

  const user = useUserStore()
  const { data, loading, load } = useAsyncList<UserProfile | undefined>(getProfile, undefined, {
    clearOnError: true
  })
  const profile = computed(() => (data.value?.id === user.info.id ? data.value : undefined))

  watch(profile, (value) => {
    if (!value) return
    const { username, email, avatar } = value
    Object.assign(user.info, { username, email, avatar })
  })

  onActivated(() => {
    if (!loading.value) load()
  })
</script>

<template>
  <div class="user-center">
    <div v-if="profile" class="user-center-grid grid items-start gap-5">
      <ElCard shadow="never" :body-style="{ padding: 0 }" class="text-center">
        <img class="h-48 w-full object-cover" src="@imgs/user/bg.webp" alt="" />
        <div class="px-6 pb-8">
          <img
            :src="profile.avatar || AppConfig.systemInfo.default_avatar || defaultAvatar"
            class="relative mx-auto -mt-10 size-21 rounded-full border-4 border-white object-cover shadow-md"
            :alt="$t('admin.profile.avatar')"
          />
          <h2 class="mt-4 text-xl font-semibold break-all">{{ profile.username }}</h2>
          <ul class="mx-auto my-7 max-w-75 space-y-3 text-left text-sm text-g-800">
            <li
              ><SvgIcon icon="ri:mail-line" />{{
                profile.email || $t('admin.profile.no_email')
              }}</li
            >
            <li
              ><SvgIcon icon="ri:phone-line" />{{
                profile.mobile || $t('admin.profile.no_phone')
              }}</li
            >
            <li>
              <SvgIcon icon="ri:briefcase-line" />{{
                profile.positions.join($t('admin.common.separator')) ||
                $t('admin.profile.no_position')
              }}
            </li>
            <li
              ><SvgIcon icon="ri:building-line" />{{
                profile.department || $t('admin.profile.no_department')
              }}</li
            >
          </ul>
          <div
            v-if="profile.role_names.length || profile.is_super_admin"
            class="border-t border-g-300 pt-6"
          >
            <h3 class="mb-3 text-sm font-semibold">{{ $t('admin.assignment.roles') }}</h3>
            <div class="flex flex-wrap justify-center gap-2">
              <ElTag v-if="profile.is_super_admin" effect="plain">{{
                $t('admin.account.super_admin')
              }}</ElTag>
              <ElTag
                v-for="(role, index) in profile.role_names"
                :key="index"
                type="info"
                effect="plain"
              >
                {{ role }}
              </ElTag>
            </div>
          </div>
        </div>
      </ElCard>
      <div class="grid min-w-0 gap-5">
        <ProfileForm :profile="profile" @saved="data = $event" />
        <PasswordForm />
        <LoginRecords />
      </div>
    </div>
    <ElCard v-else shadow="never">
      <ElSkeleton v-if="loading" :rows="6" animated />
      <ElEmpty v-else :description="$t('admin.profile.load_error')">
        <ElButton type="primary" @click="load">{{ $t('admin.common.reload') }}</ElButton>
      </ElEmpty>
    </ElCard>
  </div>
</template>

<style scoped>
  .user-center {
    container-type: inline-size;
  }

  .user-center-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  @container (min-width: 860px) {
    .user-center-grid {
      grid-template-columns: clamp(280px, 24%, 450px) minmax(0, 1fr);
    }
  }

  .user-center :deep(.el-card__header h3) {
    font-size: 18px;
  }

  .user-center :deep(.el-form-item__label) {
    height: auto !important;
    margin-bottom: 8px;
    line-height: 20px !important;
  }

  li {
    display: flex;
    align-items: center;
    gap: 10px;
    overflow-wrap: anywhere;
  }

  li :deep(svg) {
    flex-shrink: 0;
  }
</style>
