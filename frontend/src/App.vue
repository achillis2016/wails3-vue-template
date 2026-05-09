<script setup lang="ts"></script>

<template>
  <div class="layout">
    <aside class="sidebar">
      <div class="logo-area">
        <img src="/wails.png" class="logo" alt="Wails logo" />
        <span class="app-name">demo01</span>
      </div>
      <nav class="nav">
        <router-link to="/">Home</router-link>
        <router-link to="/todo">Todo</router-link>
        <router-link to="/about">About</router-link>
      </nav>
    </aside>
    <main class="main">
      <router-view />
    </main>
  </div>
</template>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family:
    'Inter',
    -apple-system,
    BlinkMacSystemFont,
    sans-serif;
  background-color: #1b2636;
  color: rgba(255, 255, 255, 0.87);
}

.layout {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  width: 200px;
  min-width: 200px;
  background-color: #15202b;
  padding: 1.5rem 0;
  display: flex;
  flex-direction: column;
  border-right: 1px solid #2d3a4a;
}

.logo-area {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0 1.25rem 1.25rem;
  border-bottom: 1px solid #2d3a4a;
  margin-bottom: 1rem;
}

.logo {
  width: 28px;
  height: 28px;
}

.app-name {
  font-size: 1.1rem;
  font-weight: 600;
}

.nav {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  padding: 0 0.75rem;
}

.nav a {
  display: block;
  padding: 0.6rem 0.75rem;
  color: #8899aa;
  text-decoration: none;
  border-radius: 6px;
  font-size: 0.9rem;
  transition: all 0.15s;
}

.nav a:hover {
  background-color: #1e2d3d;
  color: #fff;
}

.nav a.router-link-exact-active {
  background-color: #1a3a5c;
  color: #64b5f6;
}

.main {
  flex: 1;
  overflow-y: auto;
  padding: 2rem;
}
</style>
