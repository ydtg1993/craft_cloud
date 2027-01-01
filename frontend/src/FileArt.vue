<script setup lang="ts">
import { computed } from "vue";
import type { iconType } from "./api";
const props = defineProps<{
  kind: ReturnType<typeof iconType>;
  name?: string;
  compact?: boolean;
}>();

const format = computed(() => {
  const ext = props.name?.match(/\.([a-z0-9]+)$/i)?.[1].toLowerCase();
  if (!ext) return;
  const label = ext.toUpperCase();
  if (ext === "pdf") return { label, color: "#ff958b" };
  if (/^(docx?|odt|rtf)$/.test(ext)) return { label, color: "#90b8ff" };
  if (/^(xlsx?|ods|csv|tsv)$/.test(ext)) return { label, color: "#81ddb0" };
  if (/^(pptx?|odp|key)$/.test(ext)) return { label, color: "#ffb47a" };
  if (/^(md|mdx|markdown)$/.test(ext)) return { label: "MD", color: "#b4b4ff" };
  if (/^(json|toml|ya?ml|ini)$/.test(ext))
    return { label: "{ }", color: "#ffda75" };
  if (
    /^(html?|xml|js|tsx?|jsx|py|java|cs|c|cpp|go|php|rb|rs|sh|vue|css|sql)$/.test(
      ext,
    )
  )
    return { label: "</>", color: "#bca7ff" };
  if (ext === "psd") return { label, color: "#98d6ff" };
  if (ext === "svg") return { label, color: "#ffbd70" };
  if (/^(txt|log)$/.test(ext)) return { label, color: "#a5cfef" };
});
</script>

<template>
  <svg
    class="file-symbol"
    :class="{ compact }"
    viewBox="0 0 80 72"
    aria-hidden="true"
    fill="none"
    stroke="var(--black)"
    stroke-linejoin="round"
    stroke-linecap="round"
    stroke-width="3"
  >
    <g v-if="kind === 'folder' || kind === 'sync' || kind === 'saved'">
      <path
        d="M6 54V15q0-6 6-6h14q3 0 5 2l6 6h28q6 0 6 6v31Z"
        :fill="
          kind === 'saved' ? '#659af3' : kind === 'sync' ? '#4ec7a0' : '#ffae50'
        "
      />
      <rect
        x="14"
        y="20"
        width="49"
        height="32"
        rx="3"
        fill="#fffdf4"
        transform="rotate(-8 14 20)"
        stroke-width="2.5"
      />
      <path d="M8 25h56l2 18H9Z" fill="#f6f1ff" stroke-width="2.5" />
      <path
        d="M6 30q0-4 4-4h23q3 0 5-2l5-4q2-2 5-2h21q6 0 5.5 6l-3 32q-.5 6-7 6H13q-6 0-6-6Z"
        :fill="
          kind === 'saved' ? '#9ac9ff' : kind === 'sync' ? '#83e6bc' : '#ffda65'
        "
      />
      <path
        d="M13 39v-6h11"
        stroke="#fff"
        stroke-opacity=".78"
        stroke-width="3.6"
      />
      <g v-if="kind === 'saved'">
        <path
          d="m40 30 4 8 9 1-6.5 6.5L48 54l-8-4.5-8 4.5 1.5-8.5L27 39l9-1Z"
          fill="#ffe584"
          stroke-width="2.7"
        />
      </g>
      <path
        v-else-if="kind === 'sync'"
        d="M30 41a10 10 0 0 1 18-5l2 3m0-6v6h-6m6 6a10 10 0 0 1-18 5l-2-3m0 6v-6h6"
        stroke-width="3.4"
      />
      <g v-else>
        <rect
          x="47"
          y="46"
          width="17"
          height="8"
          rx="2"
          stroke-width="2.5"
          fill="#fffbef"
        />
      </g>
    </g>
    <g v-else-if="kind === 'channel'" transform="rotate(-10 40 36)">
      <path fill="#bcaaff" d="m18 41 6 20q1 4 5 3l5-1q3-1 2-4l-4-15Z" />
      <path
        fill="#99c9ff"
        d="M10 28h14q14 0 30-15v44Q38 43 25 44H10q-4 0-4-8t4-8Z"
      />
      <path d="M25 28v16m-12-9h5" />
      <ellipse cx="54" cy="35" rx="9" ry="23" fill="#f5f4ff" />
      <path d="M46 29q10 0 10 6t-10 7Z" fill="#ffcc64" stroke-width="2.5" />
      <path d="m66 25 5-4m-3 14h6m-8 10 5 4" stroke-width="3.5" />
    </g>
    <g v-else-if="kind === 'group'">
      <path d="M31 52v-5q0-14 18-14h5q17 0 17 15v4Z" fill="#8cdbbd" />
      <circle cx="51" cy="24" r="13" fill="#ffce9a" />
      <path
        d="M39 22q-1-13 12-13 14 1 13 14-10 0-15-7-4 5-10 6Z"
        fill="#bdacff"
      />
      <path d="M7 60v-5q0-15 20-15h5q19 0 19 16v4Z" fill="#bfafff" />
      <circle cx="29" cy="30" r="15" fill="#ffe3be" />
      <path fill="#ff9e89" d="M13 28q1-15 16-15t16 16q-9-1-15-10-6 9-17 9Z" />
      <path d="M24 32v1m10-1v1m-8 4q3 3 6 0" stroke-width="2.5" />
    </g>
    <g v-else-if="kind === 'image'">
      <rect
        x="13"
        y="9"
        width="57"
        height="48"
        rx="5"
        fill="#ffb4bf"
        transform="rotate(8 42 33)"
      />
      <g transform="rotate(-6 37 39)">
        <rect x="7" y="14" width="60" height="48" rx="5" fill="#fffaf1" />
        <path fill="#a6ddff" d="M14 21h46v34H14Z" stroke-width="2.4" />
        <circle cx="47" cy="31" r="5" fill="#ffdf70" stroke-width="2.2" />
        <path
          fill="#81dcad"
          d="m14 45 12-13 13 14 8-6 13 11v4H14Z"
          stroke-width="2.4"
        />
      </g>
    </g>
    <g v-else-if="kind === 'video'">
      <rect x="10" y="25" width="60" height="38" rx="5" fill="#c6acff" />
      <path fill="#fffdf5" d="m34 34 16 10-16 10Z" />
      <g transform="rotate(-12 10 25)">
        <rect x="10" y="14" width="60" height="11" rx="3" fill="#fffdf5" />
        <path
          fill="var(--black)"
          stroke="none"
          d="M16 14h8l7 11h-8Zm17 0h8l7 11h-8Zm17 0h8l7 11h-8Z"
        />
      </g>
    </g>
    <g v-else-if="kind === 'audio'">
      <rect x="12" y="8" width="56" height="56" rx="12" fill="#ffb7c9" />
      <circle cx="40" cy="36" r="21" fill="#fff4f7" stroke-width="2.5" />
      <path d="M35 44V30l14-4v15" stroke-width="3.5" />
      <path d="m35 34 14-4" />
      <ellipse cx="31" cy="45" rx="4" ry="3" fill="var(--black)" />
      <ellipse cx="45" cy="42" rx="4" ry="3" fill="var(--black)" />
    </g>
    <g v-else-if="kind === 'archive'">
      <rect x="12" y="8" width="56" height="56" rx="6" fill="#ffb779" />
      <path d="M19 24v-9h7" stroke="#fff0cf" stroke-width="3.5" />
      <path d="M32 9v54m16-54v54" stroke-width="2.5" />
      <path d="M33 15h7m0 6h7m-14 6h7m0 6h7m-14 6h7" stroke-width="4" />
      <path d="M34 43h12l3 13H31Z" fill="#fff7e1" />
      <path d="M39 51h2" />
    </g>
    <g v-else>
      <path
        d="M16 59V12q0-6 6-6h25l17 17v36q0 6-6 6H22q-6 0-6-6Z"
        fill="#fffdf7"
      />
      <path
        d="M47 6v12q0 5 5 5h12Z"
        :fill="format ? format.color : '#99cfff'"
      />
      <path d="M25 19h10M25 27h15" />
      <template v-if="format">
        <rect
          x="10"
          y="34"
          width="49"
          height="23"
          rx="4"
          :fill="format.color"
          stroke-width="2.5"
        />
        <text
          v-if="!compact"
          x="34.5"
          y="51"
          fill="var(--black)"
          text-anchor="middle"
          font-weight="bold"
          :font-size="format.label.length > 3 ? 14 : 16"
          stroke-width="0.55"
        >
          {{ format.label }}
        </text>
        <path v-else d="M20 45h22" />
      </template>
      <path v-else d="M25 36h28M25 44h28m-28 8h15" />
    </g>
  </svg>
</template>
