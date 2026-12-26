<script setup lang="ts">
  defineProps<{ active: boolean }>()
</script>

<template>
  <main class="panel" :class="{ card: active }">
    <slot />
  </main>
</template>

<style scoped>
  .panel {
    grid-column: 2;
    place-self: center;
    width: min(384px, 100% - 2 * var(--gutter));
    margin-block: 12px 32px;
    animation: enter 0.35s ease-out;
  }

  .card {
    width: min(432px, 100% - 2 * var(--gutter));
    padding: 28px clamp(20px, 6vw, 36px) 36px;
    background: var(--default-box-color);
    border: 1px solid var(--admin-gray-300);
    border-radius: 20px;
    box-shadow:
      0 12px 40px -16px rgb(20 30 54 / 12%),
      0 2px 4px rgb(20 30 54 / 3%);
  }

  @media (height < 760px) {
    .panel {
      margin-block: 10px;
    }

    .card {
      padding-block: 16px 24px;
    }
  }

  @media (width < 380px) {
    .card {
      width: calc(100% - 24px);
      padding-inline: 16px;
    }
  }

  @keyframes enter {
    from {
      opacity: 0;
      transform: translateY(8px);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .panel {
      animation: none;
    }
  }
</style>
