import { createRouter, createWebHashHistory } from 'vue-router';

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('../pages/home/index.vue'),
    },
    {
      path: '/todo',
      name: 'todo',
      component: () => import('../pages/todo/index.vue'),
    },
    {
      path: '/edit',
      name: 'edit',
      component: () => import('../pages/edit/index.vue'),
    },
    {
      path: '/about',
      name: 'about',
      component: () => import('../pages/about/index.vue'),
    },
    {
      path: '/notify',
      name: 'notify',
      component: () => import('../pages/notify/index.vue'),
    },
  ],
});

export default router;
