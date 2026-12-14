<script setup lang="ts">
import { portalSites } from "~/data/portal";
</script>

<template>
  <section id="sites" class="nav-sites" aria-labelledby="sites-title">
    <div class="nav-block-top">
      <h2 id="sites-title">月离站群</h2>
      <span class="nav-count">{{ portalSites.length }} 个网站</span>
    </div>
    <div class="nav-sites-grid">
      <article v-for="site in portalSites" :key="site.id" :aria-labelledby="`portal-${site.id}`">
        <a :href="site.url" class="nav-site-link">
          <img :src="site.logo" alt="" width="32" height="32" loading="lazy" />
          <h3 :id="`portal-${site.id}`">{{ site.name }}</h3>
          <span>{{ site.hostname }}</span>
          <UIcon name="i-tabler-arrow-up-right" class="nav-out" aria-hidden="true" />
        </a>
        <ul aria-label="快速入口">
          <li v-for="link in site.links" :key="link.path"><a :href="link.url">{{ link.title }}</a></li>
        </ul>
      </article>
    </div>
  </section>
</template>
