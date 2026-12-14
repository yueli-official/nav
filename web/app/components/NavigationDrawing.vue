<script setup lang="ts">
defineProps<{ motif: "compass" | "layers" | "orbit" | "route" }>();
const hatch = useId();
</script>

<template>
  <svg
    class="nav-drawing" viewBox="-256 -118 512 236"
    fill="none" stroke="currentColor" stroke-linejoin="round"
    aria-hidden="true" focusable="false"
  >
    <defs>
      <pattern :id="hatch" patternUnits="userSpaceOnUse" width="5" height="5">
        <path d="M0 5 5 0" stroke-width="1.1" />
      </pattern>
    </defs>

    <g opacity=".26">
      <path d="M-248 0H248M0-116V116M-195-84H175M-168 84H208M-84-110V110M84-110V110" />
      <path d="M-180 64 180-64M-165-59 165 59M-162-98V98M162-98V98" stroke-dasharray="3 5" />
    </g>
    <path d="M-167 0h10m-5-5V5M157 0h10m-5-5V5M79-84h10m-5-5v10M-89 84h10m-5-5v10" opacity=".72" />

    <g v-if="motif === 'compass'">
      <circle r="100" stroke-dasharray="2 5" opacity=".5" />
      <circle r="84" stroke-width="1.35" />
      <circle r="78" stroke-width="6" pathLength="72" stroke-dasharray=".14 .86" opacity=".66" />
      <circle r="73" stroke-width="12" pathLength="12" stroke-dasharray=".045 .955" />
      <circle r="55" stroke-dasharray="2 3" opacity=".54" />
      <path d="M-60-60 60 60M-60 60 60-60" opacity=".25" />
      <path d="M0-55A55 55 0 0 0-55 0H0Z" :fill="`url(#${hatch})`" stroke="none" opacity=".43" />
      <path d="M-84 0C-238-5-49-72 84-30" stroke-dasharray="4 5" opacity=".7" />
      <path d="M-136-24C-229 61 148 48 152 8Q154 0 130-10" stroke-width="1.25" transform="rotate(-12)" />
      <g transform="rotate(35)" stroke-width="1.5">
        <path d="M0-108V108" stroke-dasharray="3 4" />
        <path d="M0 92-20 0H20Z" fill="var(--nav-paper)" />
        <path d="M0 92V0H20Z" :fill="`url(#${hatch})`" />
        <path d="M0-92-20 0 0 10 20 0Z" fill="var(--nav-blue)" stroke="var(--nav-blue)" />
        <path d="M0-92V10L20 0Z" fill="var(--nav-ink)" stroke="none" opacity=".45" />
      </g>
      <circle r="8" fill="var(--nav-paper)" stroke-width="1.5" />
      <circle r="3" fill="var(--nav-ink)" stroke="none" />
      <g fill="var(--nav-blue)" stroke="var(--nav-paper)" stroke-width="1.5">
        <circle cx="-84" cy="0" r="4" />
        <circle cx="84" cy="0" r="4" />
        <circle cx="150" cy="-24" r="4.5" />
      </g>
    </g>

    <g v-else-if="motif === 'layers'" stroke-width="1.5">
      <path d="M-112 44 0-2 112 44 0 90Z" :fill="`url(#${hatch})`" />
      <path d="M-112 0 0-46 112 0 0 46Z" fill="var(--nav-paper)" />
      <path d="M-112-44 0-90 112-44 0 2Z" fill="var(--nav-tint)" />
      <path d="M-112-44 0 2 112-44" stroke="var(--nav-blue)" stroke-width="2.5" />
      <path d="M-112-44V44M112-44V44M0 2V90" stroke-dasharray="3 5" />
      <path d="M-58-22 0-46 58-22 0 2Z" fill="var(--nav-blue)" stroke="none" />
      <circle cx="-112" cy="-44" r="4" fill="currentColor" />
      <circle cx="112" cy="44" r="4" fill="currentColor" />
    </g>

    <g v-else-if="motif === 'orbit'" stroke-width="1.5">
      <circle r="84" stroke-dasharray="4 5" />
      <circle r="53" :fill="`url(#${hatch})`" />
      <ellipse rx="148" ry="44" transform="rotate(-23)" />
      <ellipse rx="148" ry="44" transform="rotate(23)" />
      <g fill="var(--nav-blue)" stroke="var(--nav-paper)">
        <circle cx="136" cy="-58" r="9" /><circle cx="-136" cy="-58" r="6" /><circle r="14" />
      </g>
    </g>

    <g v-else stroke-width="1.6">
      <circle cx="-116" cy="44" r="36" :fill="`url(#${hatch})`" />
      <circle cx="96" cy="-28" r="56" />
      <circle cx="96" cy="-28" r="33" stroke-dasharray="4 4" />
      <path d="M-116 44C-110-166 8 164 96-28" stroke="var(--nav-blue)" stroke-width="3" />
      <path d="m70-9 26-19 1 32-10-14Z" fill="var(--nav-blue)" stroke="var(--nav-blue)" />
      <circle cx="-116" cy="44" r="8" fill="var(--nav-paper)" />
    </g>
  </svg>
</template>
