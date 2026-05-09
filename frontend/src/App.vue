<script setup lang="ts"></script>

<template>
  <div class="container">
    <div class="logos">
      <a data-wml-openURL="https://wails.io">
        <img src="/wails.png" class="logo" alt="Wails logo" />
      </a>
      <a data-wml-openURL="https://vuejs.org/">
        <img src="/vue.svg" class="logo vue" alt="Vue logo" />
      </a>
    </div>
    <nav class="nav">
      <router-link to="/">Home</router-link>
      <router-link to="/about">About</router-link>
    </nav>
    <router-view />
  </div>
</template>

<style scoped>
.logos {
  margin-bottom: 0.5rem;
}

.logo {
  height: 6em;
  padding: 1.5em;
  will-change: filter;
}

.logo:hover {
  filter: drop-shadow(0 0 2em #e80000aa);
}

.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}

.nav {
  margin-bottom: 1.5rem;
  display: flex;
  gap: 1.5rem;
}

.nav a {
  color: #646cff;
  font-weight: 500;
  text-decoration: none;
}

.nav a.router-link-exact-active {
  color: #42b883;
}
</style>
