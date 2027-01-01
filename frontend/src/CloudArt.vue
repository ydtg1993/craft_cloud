<template>
  <svg
    viewBox="0 0 480 345"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    aria-hidden="true"
  >
    <defs>
      <pattern id="dots" width="5" height="5" patternUnits="userSpaceOnUse">
        <circle cx="2.5" cy="2.5" r="1.1" fill="#161616" />
      </pattern>
      <path
        id="cloud"
        d="M140 258C48 257 47 137 134 132C148 31 286 25 317 117C408 92 436 248 335 257Z"
      />
      <path id="star" d="M0-29Q4-4 25 0Q4 4 0 29Q-4 4-25 0Q-4-4 0-29Z" />
    </defs>
    <g
      stroke="#131313"
      stroke-width="5"
      stroke-linejoin="round"
      stroke-linecap="round"
    >
      <ellipse
        cx="239"
        cy="297"
        rx="128"
        ry="13"
        fill="url(#dots)"
        stroke="none"
      />
      <path
        d="M304 114Q365 132 410 69"
        stroke-dasharray="5 10"
        stroke-width="3"
      />
      <g transform="translate(350 22) rotate(-5)">
        <path fill="#111" d="M0 36L100 6 61 86 38 58 19 73 21 51Z" />
        <path fill="#9abaff" d="M-4 30L94 0 55 80 33 52 13 67 16 45Z" />
        <path fill="white" d="M-4 30L94 0 16 45Z" />
        <path fill="#6193fe" d="M13 67L16 45 94 0 29 54Z" stroke-width="3" />
      </g>
      <g transform="rotate(-6 230 180)">
        <use href="#cloud" fill="#111" transform="translate(5 10)" />
        <use href="#cloud" fill="#fff" />
        <path
          d="M89 208Q104 239 142 237H333Q376 234 385 193Q385 244 335 252H140Q101 252 89 208"
          fill="#b9e8fc"
          stroke="none"
        />
        <path d="M159 115Q169 89 199 81" stroke-width="7" />
        <path d="M209 79l3-1" stroke-width="6" />
        <g fill="#141414" stroke="none">
          <ellipse cx="202" cy="165" rx="10" ry="19" />
          <ellipse cx="278" cy="165" rx="10" ry="19" />
          <g fill="white">
            <circle cx="205" cy="156" r="3" />
            <circle cx="281" cy="156" r="3" />
          </g>
          <ellipse cx="175" cy="192" rx="19" ry="10" fill="#ff99ad" />
          <ellipse cx="304" cy="192" rx="19" ry="10" fill="#ff99ad" />
        </g>
        <path d="M221 187Q239 214 259 187" stroke-width="6" />
      </g>
      <g transform="translate(40 219) rotate(13)">
        <path d="M3 9H39L51 22H106V81H3Z" fill="#131313" />
        <path d="M0 0H36L47 12H100V74H0Z" fill="#8b67ed" />
        <path d="M18 21V-2H70L83 10V41H18Z" fill="white" stroke-width="4" />
        <path d="M0 24H107L100 74H0Z" fill="#c1a0ff" />
        <path d="M42 50H62m-10-10v20" stroke-width="5" />
      </g>
      <g fill="white" stroke-width="4">
        <use href="#star" transform="translate(90 68) scale(.95)" />
        <use href="#star" transform="translate(420 210) scale(.56)" />
        <use href="#star" transform="translate(337 284) scale(.54)" />
      </g>
      <path
        d="M47 138l16 6m-39 15 27 2m8 18-15 3M400 272l12 12m-30-3 6 15m21-43 16 5"
        stroke-width="5"
      />
      <path d="M286 44q-7-19-18-26m36 31 3-20m11 29 10-9" />
      <circle cx="143" cy="31" r="5" fill="#ff9984" />
      <circle cx="429" cy="142" r="6" fill="#ff9984" />
    </g>
  </svg>
</template>
