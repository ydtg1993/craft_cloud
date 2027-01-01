<script setup lang="ts">
defineProps<{
  name:
    | "files"
    | "transfer"
    | "sync"
    | "settings"
    | "about"
    | "plane"
    | "moon"
    | "sun"
    | "upload"
    | "profile"
    | "download";
}>();
</script>

<template>
  <svg
    class="craft-icon"
    viewBox="0 0 32 32"
    fill="none"
    stroke="var(--black)"
    stroke-width="2.1"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <g v-if="name === 'files'">
      <path
        fill="#ffa961"
        d="M3 24V8q0-3 3-3h7l4 4h9q3 0 3 3v12q0 3-3 3H6q-3 0-3-3Z"
      />
      <path fill="#fffdf7" d="M7 21V11l16-4 2 14Z" />
      <path fill="#ffda63" d="M3 14h26v10q0 3-3 3H6q-3 0-3-3Z" />
      <path d="M8 19h5" />
    </g>
    <g v-else-if="name === 'transfer'">
      <path fill="#94c8ff" d="M7 22V11H3l7-8 7 8h-4v11Z" />
      <path fill="#ffae8f" d="M25 10v11h4l-7 8-7-8h4V10Z" />
    </g>
    <g v-else-if="name === 'sync'">
      <path
        fill="#84e5c1"
        d="M3 16A13 13 0 0 1 24 6l3-3 1 11-11-1 3-3a7 7 0 0 0-11 6Z"
      />
      <path
        fill="#a6d0ff"
        d="M29 16A13 13 0 0 1 8 26l-3 3-1-11 11 1-3 3a7 7 0 0 0 11-6Z"
      />
    </g>
    <g v-else-if="name === 'settings'">
      <path
        fill="#c8adff"
        d="M13 3h6l1 3 3 1 3-1 3 5-2.5 3v4l2.5 3-3 5-3-1-3 1-1 3h-6l-1-3-3-1-3 1-3-5 2.5-3v-4L3 11l3-5 3 1 3-1Z"
      />
      <circle cx="16" cy="16" r="5" fill="#fffdf8" />
    </g>
    <g v-else-if="name === 'about'">
      <path
        fill="#ffb4c0"
        d="M4 15C4 8 9 3 16 3s13 5 13 12-6 12-13 12q-3 0-5-1l-7 3 1.5-8Q4 18 4 15Z"
      />
      <path d="M14 15h2v6m-2 0h4" stroke-width="2.6" />
      <circle cx="16" cy="10" r="1.6" fill="var(--black)" stroke="none" />
    </g>
    <g v-else-if="name === 'plane'">
      <path fill="#fffefa" d="M2 14 30 3l-9 26-8-8-5 4 1-8Z" />
      <path fill="#63aeff" d="M9 17 30 3 13 21l-5 4Z" />
      <path fill="#a5daff" d="M8 25l5-4-2-2Z" stroke-width="1.5" />
    </g>
    <g v-else-if="name === 'moon'">
      <path fill="#c6acff" d="M25 21A12 12 0 1 1 12 4c-4 11 4 18 13 17Z" />
      <path
        fill="#ffdf76"
        d="M23 3q1 5 5 6-4 1-5 6-1-5-5-6 4-1 5-6Z"
        stroke-width="1.7"
      />
    </g>
    <g v-else-if="name === 'sun'">
      <path
        d="M16 2v3m0 22v3M2 16h3m22 0h3M6 6l2 2m16 16 2 2M6 26l2-2M24 8l2-2"
        stroke="#ffe193"
        stroke-width="2.7"
      />
      <circle cx="16" cy="16" r="8" fill="#ffda66" />
      <path d="M12 15q0-2 3-3" stroke="#fff4ca" />
    </g>
    <g v-else-if="name === 'upload'">
      <path
        fill="#fffdf8"
        d="M9 24C1 24 0 12 8 11c2-10 16-9 17 1 7 1 6 12-1 12Z"
      />
      <path fill="#b89afb" d="M13 29V19H9l7-8 7 8h-4v10Z" />
    </g>
    <g v-else-if="name === 'download'">
      <rect x="3" y="5" width="26" height="19" rx="3" fill="#a6d0ff" />
      <path d="M16 9v10m-4-4 4 4 4-4M11 28h10m-5-4v4" />
    </g>
    <g v-else-if="name === 'profile'">
      <path fill="#ffdb71" d="M3 29q1-10 13-10t13 10" />
      <circle fill="#ffefe0" cx="16" cy="13" r="9" />
      <path d="M12 12v1m8-1v1m-6 3q2 2 4 0" stroke-width="1.8" />
      <path fill="#8b73bf" d="M6 12q-1-10 10-10 9 0 10 10-6-1-8-6-4 5-12 6Z" />
    </g>
  </svg>
</template>
