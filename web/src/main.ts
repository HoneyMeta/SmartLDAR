import { createApp } from 'vue'
import ElementPlus from 'element-plus'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import enLocale from 'element-plus/es/locale/lang/en'
import { isEn } from './i18n'
import 'element-plus/dist/index.css'
import 'element-plus/theme-chalk/dark/css-vars.css'
import './design/tokens.css'
import './design/base.css'
import './theme'
import App from './App.vue'
import { router } from './router'

createApp(App).use(router).use(ElementPlus, { locale: isEn ? enLocale : zhCn }).mount('#app')
