<template>
  <div class="app-layout">
    <nav class="sidebar">
      <div class="sidebar-header">
        <h2>IoT 管理</h2>
      </div>
      <ul class="nav-menu">
        <li>
          <router-link to="/products" :class="{ active: $route.path === '/products' }">
            <span class="icon">📦</span>
            产品管理
          </router-link>
        </li>
        <li>
          <router-link to="/devices" :class="{ active: $route.path === '/devices' }">
            <span class="icon">🔧</span>
            设备管理
          </router-link>
        </li>
      </ul>
    </nav>
    <main class="main-content">
      <router-view />
    </main>
  </div>
</template>

<script setup lang="ts">
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Oxygen',
    'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans', 'Helvetica Neue',
    sans-serif;
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  background: #f5f5f5;
}

.app-layout {
  display: flex;
  min-height: 100vh;
}

.sidebar {
  width: 250px;
  background: #2c3e50;
  color: white;
  position: fixed;
  height: 100vh;
  overflow-y: auto;
}

.sidebar-header {
  padding: 20px;
  border-bottom: 1px solid #34495e;
}

.sidebar-header h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.nav-menu {
  list-style: none;
  padding: 0;
  margin: 0;
}

.nav-menu li a {
  display: flex;
  align-items: center;
  padding: 15px 20px;
  color: #bdc3c7;
  text-decoration: none;
  transition: all 0.3s;
}

.nav-menu li a:hover {
  background: #34495e;
  color: white;
}

.nav-menu li a.active {
  background: #3498db;
  color: white;
}

.nav-menu li a .icon {
  margin-right: 10px;
  font-size: 18px;
}

.main-content {
  flex: 1;
  margin-left: 250px;
  background: #f5f5f5;
  min-height: 100vh;
}
</style>
