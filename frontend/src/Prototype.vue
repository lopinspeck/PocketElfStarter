<script setup>
import {ref,computed,onMounted} from 'vue'
import {Plus,ClipboardCopy,Trash2,Pencil,Search,Archive} from 'lucide-vue-next'
import {handoff} from './catalog.js'
const props=defineProps(['spec','unit','api','hasGuide'])
const emit=defineEmits(['copy','guide','error'])
const rows=ref([]),query=ref(''),editing=ref(null),deleting=ref(null),pending=ref(false),fault=ref('')
const task=ref(props.spec.prompt)
const filtered=computed(()=>rows.value.filter(r=>Object.values(r.values).some(s=>s.toLowerCase().includes(query.value.trim().toLowerCase()))))
const plan=computed(()=>handoff(props.unit,task.value.trim()+'\n目前已有空白表單和增修查刪功能，請沿用目前的欄位，保留現有紀錄。'))
async function load(){try{rows.value=await props.api.ListRecords(props.unit.id)}catch(e){emit('error',String(e))}}
onMounted(load)
function begin(row){
  fault.value=''
  editing.value={key:row?.key||0,values:Object.fromEntries(props.spec.fields.map(f=>[f,row?.values[f]||'']))}
}
async function save(remove=false){
  if(pending.value)return
  pending.value=true
  try{
    if(remove)await props.api.DeleteRecord(props.unit.id,deleting.value.key)
    else await props.api.SaveRecord(props.unit.id,editing.value.key,editing.value.values)
    editing.value=deleting.value=null;query.value=''
    await load()
  }catch(e){fault.value=String(e)}finally{pending.value=false}
}
</script>
<template>
  <section class="work panel">
    <div class="row work-title"><h2>{{unit.name}}<span class="label">練習原型</span></h2></div>
    <div class="row actions">
      <div class="search"><Search/><input aria-label="搜尋紀錄" placeholder="搜尋練習紀錄" type="search" v-model="query"></div>
      <button class="primary" @click="begin()"><Plus/>新增紀錄</button>
    </div>
    <div class="table">
      <table><thead><tr><th v-for="f in spec.fields" :key="f">{{f}}</th><th>操作</th></tr></thead>
      <tbody><tr v-for="r in filtered" :key="r.key">
        <td v-for="f in spec.fields" :key="f">{{r.values[f]}}</td>
        <td><button class="quiet" aria-label="修改" @click="begin(r)"><Pencil/></button><button class="quiet" aria-label="刪除" @click="deleting=r;fault=''"><Trash2/></button></td>
      </tr></tbody></table>
    </div>
    <div v-if="!filtered.length" class="empty compact"><Archive/><b>{{rows.length?'沒有符合的紀錄':'目前沒有練習紀錄'}}</b><p v-if="!rows.length">按「新增紀錄」試填一筆虛構資料。</p></div>
    <p class="hint">共 {{rows.length}} 筆，保存在這個專案的本機資料庫。{{unit.id==='line'?'僅供記錄模擬訊息，不會對外傳送。':unit.id==='veil'?'尚未實作去識別化，請勿輸入個資。':''}}</p>
    <div class="extend"><label for="extra">下一步想加入什麼功能？</label>
      <textarea id="extra" v-model="task" rows="2" maxlength="4000"/>
      <div class="row"><code>modules/{{unit.id}}/Panel.vue</code><button class="secondary" :disabled="!task.trim()" @click="emit('copy',plan)"><ClipboardCopy/>複製開發提示詞</button></div>
    </div>
  </section>
  <v-dialog :model-value="!!editing" @update:model-value="editing=null" :persistent="pending" max-width="570" scrollable>
    <form class="dialog" v-if="editing" @submit.prevent="save()">
      <h2>{{editing.key?'修改':'新增'}}紀錄</h2>
      <label v-for="f in spec.fields" :key="f">{{f}}<input type="text" maxlength="500" v-model="editing.values[f]" autocomplete="off"></label>
      <p v-if="fault" class="error">{{fault}}</p>
      <div class="actions"><button class="primary" :disabled="pending">儲存紀錄</button><button class="secondary" type="button" @click="editing=null">取消</button></div>
    </form>
  </v-dialog>
  <v-dialog :model-value="!!deleting" @update:model-value="deleting=null" :persistent="pending" max-width="440">
    <div class="dialog"><h2>刪除這筆練習紀錄？</h2><p>刪除後無法復原。</p><p class="error" v-if="fault">{{fault}}</p><div class="actions"><button class="primary danger" :disabled="pending" @click="save(true)">確認刪除</button><button class="secondary" @click="deleting=null">取消</button></div></div>
  </v-dialog>
</template>
