<script setup lang="ts">
  import illustration from './illustration.webp'

  defineProps<{ showIntro: boolean }>()
</script>

<template>
  <aside class="cover">
    <img :src="illustration" alt="" />
    <template v-if="showIntro">
      <strong>{{ $t('admin.login.title') }}</strong>
      <span>{{ $t('admin.login.stack') }}</span>
    </template>
  </aside>
</template>

<style scoped>
  .cover {
    position: absolute;
    inset: 0 auto 0 0;
    z-index: -1;
    display: grid;
    place-content: center;
    justify-items: center;
    width: var(--cover);
    padding: 0 3%;
    overflow: hidden;
    background: color-mix(in srgb, var(--main-color) 9%, var(--default-box-color));
    text-align: center;
    font-size: clamp(19px, 1.7vw, 30px);
    line-height: 1.45;
  }

  .cover img {
    width: min(38vw, 60svh, 620px);
    max-width: 100%;
  }

  .cover strong {
    margin-top: 1.1em;
    font-weight: 600;
  }

  .cover span {
    margin-top: 0.6em;
    color: var(--admin-gray-600);
    font-size: max(14px, 0.64em);
  }

  @media (width < 900px) {
    .cover {
      display: none;
    }
  }
</style>
