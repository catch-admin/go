<script setup lang="ts">
  import { useId } from 'vue'
  defineProps<{ kind: 'tasks' | 'messages' | 'events' }>()
  const id = useId()
  const face = 'url(#' + id + '-face)'
  const side = 'url(#' + id + '-side)'
  const paper = 'url(#' + id + '-paper)'
</script>
<template>
  <svg viewBox="0 0 88 80" fill="none" :class="kind" aria-hidden="true">
    <defs>
      <linearGradient :id="id + '-face'" x1="0%" x2="75%" y1="0%" y2="100%">
        <stop stop-color="var(--light)" />
        <stop offset="1" stop-color="var(--ink)" />
      </linearGradient>
      <linearGradient :id="id + '-side'" x1="0%" x2="100%" y1="0%" y2="100%">
        <stop stop-color="var(--ink)" />
        <stop offset="1" stop-color="var(--deep)" />
      </linearGradient>
      <linearGradient :id="id + '-paper'" x1="20%" x2="68%" y1="0%" y2="100%">
        <stop stop-color="white" />
        <stop offset="1" stop-color="var(--mist)" />
      </linearGradient>
    </defs>
    <g v-if="kind === 'tasks'">
      <g transform="rotate(12 47 40)">
        <rect x="30" y="11" width="41" height="54" rx="7" fill="var(--mist)" />
        <rect x="27" y="10" width="41" height="54" rx="7" :fill="face" opacity=".48" />
      </g>
      <g transform="rotate(-10 38 40)">
        <rect x="17" y="13" width="43" height="54" rx="7" :fill="side" />
        <rect x="15" y="11" width="43" height="54" rx="7" :fill="face" />
        <rect x="20" y="16" width="33" height="43" rx="4" :fill="paper" />
        <rect x="27" y="9" width="19" height="9" rx="3" :fill="side" />
        <path
          d="M27 28h19M27 35h14M27 42h9"
          stroke="var(--ink)"
          opacity=".64"
          stroke-width="3.5"
          stroke-linecap="round"
        />
      </g>
      <circle cx="59" cy="54" r="15" :fill="side" stroke="var(--mist)" stroke-width="2" />
      <path
        d="m52 54 5 5 9-10"
        stroke="white"
        stroke-width="4"
        stroke-linejoin="round"
        stroke-linecap="round"
      />
    </g>
    <g v-else-if="kind === 'messages'" transform="rotate(-9 44 40)">
      <path d="m15 33 25-20q5-4 10 0l25 20v27q0 6-6 6H21q-6 0-6-6Z" :fill="side" />
      <rect x="25" y="16" width="41" height="39" rx="5" fill="var(--mist)" />
      <rect x="23" y="14" width="41" height="39" rx="5" :fill="paper" />
      <path
        d="M31 24h23M31 32h15"
        stroke="var(--ink)"
        stroke-width="3.5"
        opacity=".64"
        stroke-linecap="round"
      />
      <path d="M15 32 45 51 75 32V60Q75 66 69 66H21Q15 66 15 60Z" :fill="face" />
      <path d="M16 63 40 44Q45 40 50 44L74 63Q73 66 69 66H21Q17 66 16 63Z" :fill="face" />
      <path d="M17 63 40 44Q45 40 50 44L73 63" stroke="white" opacity=".34" stroke-width="1.6" />
      <circle cx="65" cy="17" r="8" :fill="side" stroke="white" stroke-width="2.5" />
    </g>
    <g v-else transform="rotate(9 44 39)">
      <path d="M45 8Q58 16 73 17V35Q72 57 45 71Q18 57 17 35V17Q32 16 45 8Z" :fill="side" />
      <path d="M42 7Q55 15 70 16V34Q69 56 42 70Q15 56 14 34V16Q29 15 42 7Z" :fill="face" />
      <path
        d="M42 13Q53 19 64 21V34Q63 51 42 63Q21 51 20 34V21Q31 19 42 13Z"
        stroke="white"
        stroke-width="2.5"
        opacity=".68"
      />
      <path d="M42 14Q53 20 63 21V34Q62 51 42 62Z" fill="white" opacity=".2" />
      <path d="M42 27v11" stroke="white" stroke-width="5.5" stroke-linecap="round" />
      <circle cx="42" cy="47" r="3" fill="white" />
    </g>
  </svg>
</template>
<style scoped>
  svg {
    --ink: var(--admin-accent-fill);
    --light: color-mix(in srgb, var(--main-color) 47%, white);
    --mist: color-mix(in srgb, var(--ink) 20%, white);
    --deep: color-mix(in srgb, var(--ink) 68%, #281687);

    filter: drop-shadow(0 5px 5px color-mix(in srgb, var(--ink) 16%, transparent));
  }

  .messages {
    --ink: #16bfa5;
    --light: #7fe6db;
    --deep: #008c8c;
  }

  .events {
    --ink: #ff9c30;
    --light: #ffdb87;
    --deep: #ee601c;
  }
</style>
