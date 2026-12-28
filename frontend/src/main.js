import { createApp } from 'vue'
import { createVuetify } from 'vuetify'
import 'vuetify/styles'
import App from './App.vue'
import './style.css'
createApp(App).use(createVuetify({ theme:{ themes:{light:{colors:{primary:'#6547d8'}}}} })).mount('#app')
