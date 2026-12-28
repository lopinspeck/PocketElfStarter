import {test} from 'node:test'
import assert from 'node:assert/strict'
import {fileURLToPath} from 'node:url'
import {resolveConfig} from 'vite'

test('學員的 Panel.vue 能直接引用前端套件，不用另外建立專案', async()=>{
  const config=await resolveConfig({},'build')
  const resolve=config.createResolver()
  const panel=fileURLToPath(new URL('../../modules/todo/Panel.vue',import.meta.url))
  const app=fileURLToPath(new URL('./App.vue',import.meta.url))
  for(const dependency of ['vue','vuetify/components','lucide-vue-next']){
    const path=await resolve(dependency,panel)
    assert.ok(path,'找不到 '+dependency)
    assert.equal(path,await resolve(dependency,app))
  }
})
