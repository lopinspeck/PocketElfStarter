<script setup>
import {computed,ref} from 'vue'
import {MessageSquareText,FolderOpen,WandSparkles,ArrowRight,ClipboardCopy,BookOpen,FileBox,FileText} from 'lucide-vue-next'
import {fieldError,splitFields,suggest,handoff} from './catalog.js'
const props=defineProps(['api','unit'])
const emit=defineEmits(['created','copy','guide','error'])
const tab=ref('text'), prompt=ref(''), folder=ref(null), busy=ref(false), schema=ref(''), source=ref('')
const fields=computed(()=>splitFields(schema.value))
const problem=computed(()=>fieldError(fields.value))
const plan=computed(()=>handoff(props.unit,prompt.value.trim()+(schema.value?'\n請沿用以下欄位。\n'+fields.value.join('、'):'')+'\n先完成這次指定的功能。'))
function reset(){schema.value='';source.value=''}
const drafts={}
function change(next){
  if(tab.value===next||busy.value)return
  drafts[tab.value]={prompt:prompt.value,folder:folder.value,schema:schema.value,source:source.value}
  tab.value=next
  const d=drafts[next]
  prompt.value=d?.prompt||'';folder.value=d?.folder||null;schema.value=d?.schema||'';source.value=d?.source||''
}
function parse(){
  const spec=suggest(prompt.value,props.unit)
  schema.value=spec.fields.join('、');source.value=spec.source
}
async function select(kit){
  busy.value=true
  try{
    const item=kit?await props.api.UseKit(props.unit.id):await props.api.PickFolder(props.unit.id)
    if(!item)return
    folder.value=item;prompt.value=item.prompt
    schema.value=(item.fields.length?item.fields:props.unit.fields).join('、')
    source.value=item.fields.length?'已讀取欄名，請確認順序':'文件未指定欄名，先用本課建議欄位'
  }catch(e){emit('error',String(e))}finally{busy.value=false}
}
async function create(){
  if (busy.value||problem.value||!prompt.value.trim())return
  busy.value=true
  try{emit('created',await props.api.CreateModule(props.unit.id,prompt.value.trim(),fields.value))}
  catch(e){emit('error',String(e))}finally{busy.value=false}
}
</script>
<template>
  <section class="panel work">
    <div class="row work-title"><h2>{{unit.name}}</h2><button class="link" @click="emit('guide')"><BookOpen/>查看課程步驟</button></div>
    <div class="split">
      <div>
        <div class="tabs">
          <button :class="{on:tab==='text'}" @click="change('text')"><MessageSquareText/>輸入提示詞</button>
          <button :class="{on:tab==='folder'}" @click="change('folder')"><FolderOpen/>讀取資料夾</button>
        </div>
        <template v-if="tab==='text'">
          <div class="row"><label for="demand">你想做什麼？</label><button class="link" @click="prompt=unit.example;parse()">帶入範例</button></div>
          <textarea id="demand" rows="4" v-model="prompt" :placeholder="unit.example" maxlength="4000" @input="reset"/>
          <p class="hint">用「欄位有」列出欄名，並用頓號隔開。程式會在本機整理第一版表單。</p>
          <button class="primary" :disabled="!prompt.trim()" @click="parse"><WandSparkles/>產生欄位預覽</button>
        </template>
        <template v-else>
          <h3>選擇教材來源</h3>
          <p>可直接使用這門課的教材，或選擇含 module.json、CSV 表頭或需求說明檔的資料夾。</p>
          <div class="actions"><button class="primary" :disabled="busy" @click="select(true)"><FileBox/>讀取本課教材</button>
          <button class="secondary" :disabled="busy" @click="select(false)"><FolderOpen/>選擇資料夾</button></div>
          <p class="hint">只預覽欄位與文字需求，不匯入明細或執行檔案。</p>
          <template v-if="folder">
            <details><summary>{{folder.name}} · {{folder.files.length}} 個檔案</summary><div v-for="f in folder.files" :key="f">{{f}}</div></details>
            <label for="imported">{{folder.source}}</label>
            <textarea id="imported" v-model="prompt" rows="3" maxlength="4000"/>
          </template>
        </template>
      </div>
      <div class="preview">
        <div class="row"><h3>空白表單預覽</h3><span v-if="source" class="label">{{fields.length}} 個欄位</span></div>
        <div class="empty" v-if="!source"><FileText/><h3>還沒有建立原型</h3><p>{{tab==='text'?'輸入需求或帶入範例，先確認欄位。':'讀取資料夾後，欄位會顯示在這裡。'}}</p><p>建立後可新增、修改、搜尋及刪除練習紀錄。</p></div>
        <template v-else>
          <label for="names">{{source}}</label>
          <textarea id="names" v-model="schema" rows="2" placeholder="用頓號分隔欄位"/>
          <div v-if="problem" class="error">{{problem}}</div>
          <div v-else class="field-preview"><span v-for="f in fields" :key="f">{{f}}</span></div>
          <p class="hint">只在首次建立時寫入 modules/{{unit.id}}/module.json。後續請用 Codex 擴充。</p>
          <button class="primary" :disabled="busy||!!problem||!prompt.trim()" @click="create">建立空白原型<ArrowRight/></button>
        </template>
      </div>
    </div>
    <div class="row handoff"><span>需要自訂功能？將需求貼到這個專案的 Codex 對話。</span>
    <button class="secondary" :disabled="!prompt.trim()||!!(source&&problem)" @click="emit('copy',plan)"><ClipboardCopy/>複製開發提示詞</button></div>
  </section>
</template>
