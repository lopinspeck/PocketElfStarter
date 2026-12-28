<script setup>
import {computed, onMounted, reactive, ref, watch} from 'vue'
import {CheckCircle2, X, Plus, Trash2, Send, ChevronRight, Smartphone, MessageCircleMore, FileText, ShieldCheck, LoaderCircle, ArrowLeft, Unplug, MessageSquareText, ExternalLink, Check, BookOpen, KeyRound, UserRound} from 'lucide-vue-next'
import {courseHome} from './catalog.js'
import './line-sender.css'

const props=defineProps({api:Object})
const open=ref(false), busy=ref(''), error=ref(''), account=ref(null)
const token=ref(''), user=ref(''), stage=ref('edit'), ticket=ref(''), receipt=ref(null)
const sample='🎉 恭喜串接Line@官方帳號訊息通知 OVER ✅'
const card=reactive({
  kind:'text', text:sample,
  kicker:'12/29（二）　台北場',title:'AI 智慧事務所實戰',
  body:sample.replace('訊息通知','\n訊息通知'),
  fields:[{label:'上半場',value:'銀行函證管理、去識別化工具'},{label:'下半場',value:'從待辦管理平台到 LINE 自動化'}],
  note:'🔔 開始實作後，請沿用同一份專案。',
  actions:[
    {label:'簡報首頁',url:courseHome},
    {label:'學員專案',url:'https://github.com/lopinspeck/PocketElfStarter/releases/latest'},
  ],
})
const isText=computed(()=>card.kind==='text')
const linked=computed(()=>!!account.value?.name)
const step=ref(1)
const changed=computed(()=>!!(token.value.trim()||user.value.trim()))
const canCheck=computed(()=>linked.value||!!(token.value.trim() && user.value.trim()))
const details=computed(()=>card.fields.filter(f=>f.label.trim()||f.value.trim()))
const links=computed(()=>card.actions.filter(a=>a.label.trim()||a.url.trim()))
const valid=computed(()=>isText.value?!!card.text.trim():!!card.title.trim())
const connectedName=computed(()=>account.value?.name||'LINE 官方帳號')
const editing=computed(()=>stage.value==='edit')

async function run(label,action){
  if(busy.value)return
  busy.value=label
  error.value=''
  try{await action()}catch(e){error.value=e?.message||String(e)}
  finally{busy.value=''}
}
onMounted(async()=>{
  if(!props.api?.LineAccountStatus)return
  try{
    account.value=await props.api.LineAccountStatus()
  }catch{ /* 仍可手動檢查連線 */ }
})
function clearInput(){token.value='';user.value=''}
function edit(){
  stage.value='edit'
  ticket.value=''
  receipt.value=null
  error.value=''
}
watch(open,show=>{
  if(!show){
    finishDraft('cancelled')
    clearInput()
    step.value=1
    edit()
  }
})
async function connect(){
  account.value=await props.api.LineConnect(token.value.trim(),user.value.trim())
  clearInput()
}
function openConsole(){
  const url='https://developers.line.biz/console/'
  if(window.runtime?.BrowserOpenURL)window.runtime.BrowserOpenURL(url)
  else window.open(url,'_blank','noopener,noreferrer')
}
function nextStep(value){
  if(busy.value||value===step.value)return
  if(value===1){edit();step.value=1;return}
  if(!canCheck.value)return
  run('connect',async()=>{
    if(!linked.value||changed.value)await connect()
    edit()
    step.value=2
  })
}
function disconnect(){
  run('disconnect',async()=>{
    await props.api.LineDisconnect()
    account.value=null
    clearInput()
    edit()
  })
}
function preview(){
  run('preview',async()=>{
    if(!linked.value){step.value=1;return}
    const draft=isText.value?{kind:'text',text:card.text}:{...card,text:''}
    ticket.value=await props.api.LinePreview(draft)
    stage.value='confirm'
  })
}
function send(event){
  if(event.detail>1)return
  if(stage.value!=='confirm'||!ticket.value)return
  run('send',async()=>{
    receipt.value=await props.api.LineSend(ticket.value)
    ticket.value=''
    stage.value='sent'
    finishDraft('accepted')
  })
}
// 學員模組只交接草稿。收件人、連線資料與發送確認由同一個對話框管理。
let finish=null
function finishDraft(status){
  if(!finish)return
  finish({status,kind:card.kind})
  finish=null
}
function openSettings(){
  if(open.value || busy.value)return
  edit()
  step.value=1
  open.value=true
}
function openDraft(draft){
  if(open.value||busy.value)return Promise.reject(new Error('請先關閉目前的發送視窗。'))
  if(draft?.kind==='text'){
    card.text=String(draft.text??'')
  }else if(draft?.kind==='info'){
    for(const key of ['title','body','kicker','note'])card[key]=String(draft[key]??'')
    card.fields=(draft.fields||[]).map(({label,value})=>({label:String(label??''),value:String(value??'')}))
    card.actions=(draft.actions||[]).map(({label,url})=>({label:String(label??''),url:String(url??'')}))
  }else{
    return Promise.reject(new Error('請選擇文字卡或資訊卡。'))
  }
  card.kind=draft.kind
  edit()
  step.value=linked.value?2:1
  open.value=true
  return new Promise(resolve=>{finish=resolve})
}
defineExpose({openSettings,openDraft,account})
</script>

<template>
  <button type="button" class="line-launch" title="Line@ 發送" aria-label="Line@ 發送" aria-haspopup="dialog" @click="openSettings">
    <MessageCircleMore aria-hidden="true"/>
  </button>
  <v-dialog v-model="open" max-width="960" :persistent="!!busy" aria-labelledby="line-title" class="line-overlay">
    <div class="line-sheet">
      <div class="ls-header">
        <span class="ls-brand"><MessageCircleMore/></span>
        <h2 id="line-title">Line@ 發送</h2>
        <span v-if="linked" class="ls-status"><i/>已連線　{{account.name}}</span>
        <button aria-label="關閉 Line@ 發送" class="quiet" :disabled="!!busy" @click="open=false"><X/></button>
      </div>
      <v-stepper class="ls-steps" :model-value="step" :mobile="false" flat hide-actions @update:model-value="nextStep">
        <v-stepper-header>
          <v-stepper-item :value="1" title="設定" :complete="linked&&step===2" :editable="!busy" :aria-current="step===1?'step':undefined">
            <template #icon><Check v-if="linked&&step===2"/><template v-else>1</template></template>
          </v-stepper-item>
          <v-divider/>
          <v-stepper-item :value="2" title="發送測試" :editable="!busy&&canCheck" :aria-current="step===2?'step':undefined">
            <template #icon>2</template>
          </v-stepper-item>
        </v-stepper-header>
      </v-stepper>
      <div v-if="step===1" class="ls-body ls-setup">
        <div class="ls-editor">
          <h3>連接 LINE 官方帳號</h3>
          <p>{{linked?'已連線的欄位可以留白。要更換資料，直接貼上新值。':'傳給自己的 LINE，只要填下面兩格。'}}</p>
          <label><span><KeyRound/>Channel access token <small>{{linked?'已設定':'必填'}}</small></span>
            <input type="password" v-model="token" aria-label="Channel access token" autocomplete="off" autocapitalize="off" spellcheck="false" :placeholder="linked?'••••••••••••　保留目前的權杖':'貼上 Channel access token (long-lived)'" :disabled="!!busy">
          </label>
          <label><span><UserRound/>Your user ID <small>{{linked?'已設定':'必填'}}</small></span>
            <input type="password" v-model="user" aria-label="Your user ID" autocomplete="off" autocapitalize="off" spellcheck="false" :placeholder="linked?account.mask+'　保留目前的收件人':'貼上以 U 開頭的個人 ID'" :disabled="!!busy">
          </label>
          <div v-if="linked" class="ls-between ls-recipient">
            <span>收件人　{{account.recipient||'尚未取得名稱'}}　{{account.mask}}</span>
            <button :disabled="!!busy" @click="disconnect"><Unplug/>清除連線</button>
          </div>
        </div>
        <aside class="ls-key-guide">
          <h3><BookOpen/>這兩個欄位在哪裡？</h3>
          <p>打開 LINE Developers，選擇官方帳號所屬的 Provider，再選 Messaging API 頻道。</p>
          <div class="ls-guide-item"><b>1</b><div><strong>Messaging API</strong>
            <p>找到 <em>Channel access token (long-lived)</em>，複製到第一格。第一次使用時按 Issue 取得。</p>
          </div></div>
          <div class="ls-guide-item"><b>2</b><div><strong>Basic settings</strong>
            <p>找到 <em>Your user ID</em>，複製到第二格。這個 ID 決定訊息傳給誰。</p>
          </div></div>
          <p class="ls-tip">先用自己的 LINE 加這個官方帳號為好友，再傳一則測試訊息。</p>
          <button class="ls-console" @click="openConsole">開啟 LINE Developers<ExternalLink/></button>
        </aside>
      </div>
      <div v-else class="ls-body ls-compose" :key="stage">
        <div class="ls-editor">
          <template v-if="editing">
            <div class="ls-recipient">
              <UserRound/>收件人　{{account.recipient||'指定的使用者'}}　{{account.mask}}
            </div>
            <v-tabs v-model="card.kind" grow height="44" aria-label="訊息格式" class="ls-kind" :disabled="!!busy" color="#08764f" @update:model-value="error=''">
              <v-tab value="text"><MessageSquareText/>文字卡</v-tab>
              <v-tab value="info"><FileText/>資訊卡</v-tab>
            </v-tabs>
            <fieldset :disabled="!!busy">
              <label v-if="isText">訊息內容<small>{{card.text.length}} / 5,000</small>
                <textarea v-model="card.text" maxlength="5000" rows="5" placeholder="輸入要傳給自己的文字或 emoji"/>
              </label>
              <template v-else>
                <div class="ls-caption">
                  <label>標頭小字<input v-model="card.kicker" maxlength="60" placeholder="日期或單位名稱"></label>
                  <label>標題<input v-model="card.title" maxlength="80" placeholder="資訊卡標題"></label>
                </div>
                <label>重點訊息<textarea v-model="card.body" maxlength="1000" rows="2" placeholder="要讓收件人先看到的訊息"/></label>
                <div class="ls-between ls-small">詳細資訊
                  <button :disabled="card.fields.length>=6" @click="card.fields.push({label:'',value:''})"><Plus/>新增欄位</button>
                </div>
                <div v-for="(field,index) in card.fields" :key="index" class="ls-field">
                  <input v-model="field.label" maxlength="12" :aria-label="'第 '+(index+1)+' 項名稱'" placeholder="名稱">
                  <input v-model="field.value" maxlength="150" :aria-label="'第 '+(index+1)+' 項內容'" placeholder="內容">
                  <button :aria-label="'移除第 '+(index+1)+' 項'" @click="card.fields.splice(index,1)"><Trash2/></button>
                </div>
                <label>提醒文字<input v-model="card.note" maxlength="300" placeholder="選填，可加入 emoji"></label>
                <div class="ls-between ls-small">連結按鈕（選填）
                  <button v-if="card.actions.length<2" @click="card.actions.push({label:'',url:''})"><Plus/>新增按鈕</button>
                </div>
                <div v-for="(action,index) in card.actions" :key="index" class="ls-field">
                  <input v-model="action.label" maxlength="20" :aria-label="'按鈕 '+(index+1)+' 文字'" placeholder="按鈕文字">
                  <input v-model="action.url" maxlength="1000" :aria-label="'按鈕 '+(index+1)+' 網址'" placeholder="https://" type="url">
                  <button :aria-label="'移除按鈕 '+(index+1)" @click="card.actions.splice(index,1)"><Trash2/></button>
                </div>
              </template>
            </fieldset>
          </template>
          <div v-else class="ls-summary">
            <span class="ls-summary-icon"><CheckCircle2 v-if="receipt"/><Send v-else/></span>
            <h2>{{receipt?'LINE 已接受 1 則訊息':'確認發送給自己'}}</h2>
            <p>{{receipt?'請打開手機上的 LINE，查看官方帳號的對話。':'請核對收件人和右側訊息。按下「確認發送」後才會傳出。'}}</p>
            <dl>
              <dt>官方帳號</dt><dd>{{account.name}} {{account.handle}}</dd>
              <dt>收件人</dt><dd>{{account.recipient||'指定的使用者'}} {{account.mask}}</dd>
              <dt>訊息格式</dt><dd>{{isText?'文字卡':'資訊卡'}}</dd>
              <template v-if="!isText">
                <template v-for="(link,index) in links" :key="index"><dt>{{link.label.trim()}}</dt><dd>{{link.url.trim()}}</dd></template>
                <dt>底部廣告</dt><dd>AI 智慧事務所實戰　·　簡報首頁</dd>
              </template>
              <template v-if="receipt?.requestId"><dt>請求編號</dt><dd>{{receipt.requestId}}</dd></template>
            </dl>
          </div>
        </div>
        <aside class="ls-preview" aria-label="訊息預覽">
          <div class="ls-preview-heading"><Smartphone/>手機預覽</div>
          <div class="ls-chat">
            <div class="ls-avatar"><MessageCircleMore/></div>
            <div class="ls-col">
              <strong>{{connectedName}}</strong>
              <div v-if="isText" class="ls-bubble ls-text">{{card.text||'輸入訊息後會顯示在這裡'}}</div>
              <div v-else class="ls-bubble ls-flex">
                <div class="ls-card-header">
                  <div v-if="card.kicker.trim()">{{card.kicker.trim()}}</div>
                  <h3>{{card.title.trim()||'資訊卡標題'}}</h3>
                </div>
                <div class="ls-card-content" v-if="card.body.trim()||details.length||card.note.trim()">
                  <p v-if="card.body.trim()" class="ls-focus">{{card.body.trim()}}</p>
                  <dl v-for="(field,index) in details" :key="index">
                    <dt>{{field.label.trim()}}</dt><dd>{{field.value.trim()}}</dd>
                  </dl>
                  <p v-if="card.note.trim()" class="ls-footnote">{{card.note.trim()}}</p>
                </div>
                <div v-if="links.length" class="ls-card-links">
                  <div v-for="(action,index) in links" :key="index" :title="action.url.trim()" class="ls-cta">{{action.label.trim()||'按鈕文字'}}</div>
                </div>
                <div class="ls-banner" title="前往簡報首頁">
                  <img src="./assets/sky-engineer.png" alt="天藍小水滴軟體工程師">
                  <div><strong>AI 智慧事務所實戰</strong><small>台北場　12/29（二）</small></div>
                  <img src="./assets/orange-sprout.png" alt="橘色小芽">
                </div>
              </div>
            </div>
          </div>
        </aside>
      </div>
      <div v-if="error" class="ls-error" role="alert">{{error}}</div>
      <div class="ls-bottom">
        <span v-if="busy" role="status"><LoaderCircle class="ls-spin"/>{{busy==='send'?'正在發送…':'正在檢查…'}}</span>
        <span v-else-if="step===1"><ShieldCheck/>連線資料只保留到關閉程式</span>
        <template v-if="step===1">
          <button class="ls-primary" :disabled="!!busy||!canCheck" @click="nextStep(2)">{{linked&&!changed?'前往發送測試':'檢查連線並繼續'}}<ChevronRight/></button>
        </template>
        <template v-else-if="editing">
          <button class="ls-neutral" :disabled="!!busy" @click="nextStep(1)"><ArrowLeft/>返回設定</button>
          <button class="ls-primary" :disabled="!!busy||!valid" @click="preview">預覽發送<ChevronRight/></button>
        </template>
        <template v-else-if="!receipt">
          <button class="ls-neutral" :disabled="!!busy" @click="edit"><ArrowLeft/>回去修改</button>
          <button class="ls-primary" :disabled="!!busy" @click="send"><Send/>確認發送</button>
        </template>
        <template v-else>
          <button class="ls-neutral" @click="edit">編輯下一則</button>
          <button class="ls-primary" @click="open=false">完成</button>
        </template>
      </div>
    </div>
  </v-dialog>
</template>
