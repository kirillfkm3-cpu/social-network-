import { createRouter, createWebHistory } from 'vue-router'
import Login from '../pages/Login.vue'
import Register from '../pages/Register.vue'
import Home from '../pages/Home.vue'
import Profile from '../pages/Profile.vue'
import Groups from '../pages/Groups.vue'
import Chat from '../pages/Chat.vue'
const routes = [
  { path: '/login', component: Login },
  { path: '/register', component: Register },
  { path: '/', component: Home, meta: { auth: true } },
  { path: '/profile/:id', component: Profile, meta: { auth: true } },
  { path: '/groups', component: Groups, meta: { auth: true } },
  { path: '/chat/:id', component: Chat, meta: { auth: true } }
]
const router = createRouter({ history: createWebHistory(), routes })
router.beforeEach((to, from, next) => {
  const auth = localStorage.getItem('user')
  if (to.meta.auth && !auth) next('/login')
  else next()
})
export default router