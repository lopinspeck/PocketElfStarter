<script setup>
import {computed,ref,onMounted,nextTick,provide} from 'vue'
import {FolderCode,PanelsTopLeft,ArrowRight,House,ChevronRight,Check,ClipboardCopy,CalendarDays,MapPin,BookMarked,BookOpen,GraduationCap,Sun,Sunset,CircleHelp,CheckCircle2,ExternalLink} from 'lucide-vue-next'
import {units,agenda,slides,courseHome} from './catalog.js'
import {lessons,stepText,panelPath,practiceGuide,sources,resources,supporting as promptNames,supportingText} from './courseSteps.js'
import {todoPreview} from './todo-example/preview.js'
import './todo-example/preview.css'
import LineSender from './LineSender.vue'
import {version} from '../package.json'
const [major,month,dayCode]=version.split('.')
const releaseTag='v'+major+'.'+month.padStart(2,'0')+'.'+dayCode.padStart(5,'0')
import BankPanel from '../../modules/bank/Panel.vue'
import VeilPanel from '../../modules/veil/Panel.vue'
import TodoPanel from '../../modules/todo/Panel.vue'
import LinePanel from '../../modules/line/Panel.vue'

const sender=ref(null)
provide('lineSender',{
  openSettings:()=>sender.value.openSettings(),
  openDraft:draft=>sender.value.openDraft(draft),
  status:()=>api.LineAccountStatus(),
  get account(){return sender.value?.account??{}}
})
const panels={bank:BankPanel,veil:VeilPanel,todo:TodoPanel,line:LinePanel}
const api=window.go?.main?.App
const courses=units.filter(u=>lessons[u.id]?.length)
const totalSteps=courses.reduce((n,u)=>n+lessons[u.id].length,0)
const mode=ref('course'), current=ref(units[0]), guide=ref(false), step=ref(0)
// 等待本機課程與書籤一起載入，避免舊書籤在切換模式後才覆蓋新步驟。
const state=ref(null)
const fatal=ref(''),help=ref(false),notice=ref(''),failure=ref(false),info=ref(null),manual=ref('')
const list=computed(()=>lessons[current.value.id] ?? [])
const part=computed(()=>list.value[step.value])
const spec=computed(()=>state.value.modules[current.value.id])
const issue=computed(()=>state.value.issues[current.value.id])
// 同一份本機進度供總覽和每步的完成勾選共用。
const count=id=>lessons[id].filter((_,i)=>state.value.steps.includes(id+'-'+(i+1))).length
const completedSteps=computed(()=>courses.reduce((n,u)=>n+count(u.id),0))
const marked=i=>state.value.steps.includes(current.value.id+'-'+(i+1))
const modulePath=computed(()=>panelPath(current.value))
const lessonText=computed(()=>stepText(current.value,step.value))
const saving=ref(false),finishInput=ref(null)
function openSlides(event){
  if(!window.runtime?.BrowserOpenURL)return
  event.preventDefault()
  window.runtime.BrowserOpenURL(event.currentTarget.href)
}
const reference=ref('')
const supplementary=computed(()=>resources[current.value.id])
const readerText=computed(()=>reference.value==='step'?lessonText.value:supportingText(reference.value,current.value))
const practiceKeys=['start','schedule','brief','life','sum','pay']
let timer
function flash(text,error=false){
  failure.value=error;notice.value=text;clearTimeout(timer)
  timer=setTimeout(()=>notice.value='',error?6500:3400)
}
async function load(){
  state.value=null
  fatal.value=''
  try{
    if(!api) throw new Error('請從專案資料夾開啟百寶袋小精靈桌面程式。')
    const workspace=await api.Workspace()
    workspace.bookmarks??={}
    state.value=workspace
  }catch(e){fatal.value=String(e)}
}
onMounted(load)
async function copy(text){
  try{await api.Copy(text);flash('已複製提示詞。')}
  catch{manual.value=text}
}
function rememberLesson(){
  const id=current.value.id
  state.value.bookmarks[id]=step.value+1
  api.RememberStep(id,step.value+1).catch(e=>flash(String(e),true))
}
function copyReader(){
  if(reference.value==='step')rememberLesson()
  copy(readerText.value)
  reference.value=''
}
function change(m){
  if(guide.value&&m==='dev')rememberLesson()
  mode.value=m;guide.value=false;window.scrollTo(0,0)
}
const courseHeading=ref(null),stepList=ref(null)
async function showTools(){
  change('course')
  await nextTick()
  courseHeading.value?.scrollIntoView({block:'start'})
  courseHeading.value?.focus({preventScroll:true})
}
function showSteps(){
  window.scrollTo(0,0)
  stepList.value?.querySelector('.here')?.focus({preventScroll:true})
}
function openGuide(id,returning=false){
  const course=courses.find(u=>u.id===id)
  if(!course)return
  current.value=course;mode.value='course';guide.value=true
  const left=list.value.findIndex((_,j)=>!marked(j))
  const saved=state.value.bookmarks[id]-1
  step.value=returning && list.value[saved] ? saved : Math.max(left,0)
  window.scrollTo(0,0)
}
async function returnToLesson(){
  openGuide(current.value.id,true)
  await nextTick()
  finishInput.value?.focus({preventScroll:true})
  finishInput.value?.closest('.lesson-actions').scrollIntoView({block:'center'})
}
function openSession(row){
  if(row.guide) openGuide(row.guide);else info.value=row
}
async function mark(control){
  if(saving.value)return
  saving.value=true
  const index=step.value+1,id=current.value.id,key=id+'-'+index,done=!marked(step.value)
  try{
    await api.MarkStep(id,index,done)
    if(done)state.value.steps.push(key)
    else state.value.steps=state.value.steps.filter(k=>k!==key)
  }catch(e){control.checked=!done;flash(String(e),true)}finally{saving.value=false}
}
</script>

<template>
  <v-layout class="starter-layout">
    <v-app-bar class="starter-bar" flat height="66" extension-height="39">
      <div class="wrap topin">
        <button class="brand" @click="change('course')"><span class="brand-icon"/><strong>百寶袋小精靈</strong></button>
        <nav class="modes" aria-label="切換模式">
          <button :aria-pressed="mode==='course'" @click="change('course')"><GraduationCap/>課程模式</button>
          <button :aria-pressed="mode==='dev'" @click="change('dev')"><PanelsTopLeft/>學員開發模式</button>
        </nav>
        <div class="utilities">
          <span class="local-only">
            <span><i aria-hidden="true"/>本機練習</span>
            <small aria-label="版本">{{releaseTag}}</small>
          </span>
          <LineSender ref="sender" :api="api"/>
          <button class="quiet" aria-label="使用說明" title="使用說明" @click="help=true"><CircleHelp/></button>
        </div>
      </div>
      <template #extension>
        <div class="crumb-row">
          <v-breadcrumbs class="wrap crumbs" density="compact" aria-label="目前位置">
            <v-breadcrumbs-item><button aria-label="回到首頁" title="回到首頁" @click="change('course')"><House/></button></v-breadcrumbs-item>
            <v-breadcrumbs-divider><ChevronRight/></v-breadcrumbs-divider>
            <v-breadcrumbs-item>
              <button v-if="mode==='course'" @click="change('course')">課程模式</button>
              <button v-else @click="change('dev')">學員開發模式</button>
            </v-breadcrumbs-item>
            <v-breadcrumbs-divider><ChevronRight/></v-breadcrumbs-divider>
            <template v-if="guide">
              <v-breadcrumbs-item><button class="back" @click="showTools">實作百寶袋</button></v-breadcrumbs-item>
              <v-breadcrumbs-divider><ChevronRight/></v-breadcrumbs-divider>
              <v-breadcrumbs-item><button @click="showSteps">{{current.name}}</button></v-breadcrumbs-item>
              <v-breadcrumbs-divider><ChevronRight/></v-breadcrumbs-divider>
              <v-breadcrumbs-item aria-current="page">第 {{step+1}} 步　{{part.title}}</v-breadcrumbs-item>
            </template>
            <v-breadcrumbs-item v-else aria-current="page">{{mode==='course'?'實作百寶袋':current.name}}</v-breadcrumbs-item>
          </v-breadcrumbs>
        </div>
      </template>
    </v-app-bar>
    <v-main tag="div" class="starter-body">
  <main class="wrap" :class="{workspace:mode==='dev'}">
    <div v-if="fatal" class="panel error">{{fatal}} <button @click="load">重新讀取</button></div>
    <p v-else-if="!state" role="status" class="muted">正在讀取課程進度…</p>
    <template v-else-if="!guide">
      <section v-if="mode==='course'" class="hero">
        <div><div class="meta"><CalendarDays/>12 月 29 日（二）<span/><MapPin/>台北場</div>
          <h1>AI 智慧事務所實戰</h1>
          <p>用 Codex 開啟 PocketElfStarter，接著在同一個專案裡完成四項工具。</p>
          <div class="actions"><button class="primary" @click="reference='start'"><ClipboardCopy/>課前環境檢查</button>
          <button class="secondary" @click="change('dev')">進入學員開發模式<ArrowRight/></button></div>
        </div>
        <div class="orbit" aria-hidden="true"></div><img src="./mascot.png" alt="">
      </section>
      <template v-if="mode==='course'">
        <div class="heading">
          <h2 ref="courseHeading" tabindex="-1" class="course-heading">實作百寶袋</h2>
          <span class="count"><CheckCircle2/>已完成 {{completedSteps}} / {{totalSteps}} 步</span>
        </div>
        <div class="course-route" aria-label="開發與試用位置">
          <span><BookOpen/>選工具，複製提示詞</span><ArrowRight/>
          <span><FolderCode/>貼到 Codex 的 <b>PocketElfStarter</b> 專案</span><ArrowRight/>
          <span><PanelsTopLeft/>到「學員開發模式」選同一工具，在下方試用</span>
        </div>
        <div class="cards course-cards" aria-label="實作百寶袋">
          <button v-for="u in courses" :key="u.id" :class="['card',u.id]" @click="openGuide(u.id)">
            <div class="row"><i class="art"/><small>{{u.id==='veil'?'課後自學':'課堂實作'}}</small></div>
            <h3>{{u.name}}<ChevronRight/></h3>
            <div class="card-entry">開發入口 <code>{{panelPath(u)}}</code></div>
            <div class="course-hint"><BookMarked/>查看 {{lessons[u.id].length}} 步提示詞</div>
            <div class="progress"><span><i :style="{width:count(u.id)/lessons[u.id].length*100+'%'}"/></span>{{count(u.id)}} / {{lessons[u.id].length}}</div>
          </button>
        </div>
        <div class="course-support"><BookOpen/>簡報補充提示詞<button v-for="key in practiceKeys" :key="key" class="link" @click="reference=key">{{promptNames[key].replace('上半場 ','')}}</button></div>
        <div class="heading"><h2>今日課表</h2><a class="slide-link" :href="courseHome" target="_blank" rel="noopener noreferrer" @click="openSlides">簡報首頁<ExternalLink/></a></div>
        <div class="schedule">
          <section class="panel" v-for="(deck,n) in slides" :key="deck.url">
            <div class="session">
              <Sun v-if="!n"/><Sunset v-else/>{{n?'下午場':'上午場'}}
              <a class="slide-link" :href="deck.url" target="_blank" rel="noopener noreferrer" @click="openSlides">{{deck.name}}<ExternalLink aria-hidden="true"/></a>
            </div>
            <template v-for="r in agenda.slice(4*n,4*n+4)" :key="r.time">
              <a v-if="r.url" class="course" :href="r.url" target="_blank" rel="noopener noreferrer" @click="openSlides">
                <time>{{r.time}}</time><b>{{r.title}}</b><span>開啟簡報</span><ExternalLink aria-hidden="true"/>
              </a>
              <button v-else class="course" @click="openSession(r)">
                <time>{{r.time}}</time><b>{{r.title}}</b><ChevronRight/>
              </button>
            </template>
          </section>
        </div>
      </template>
      <template v-else>
        <div class="cards" role="group" aria-label="切換功能">
          <button v-for="u in units" :key="u.id" :class="['card','tool',u.id,{chosen:u.id===current.id}]" :aria-pressed="u.id===current.id" @click="current=u">
            <i class="art" aria-hidden="true"/>{{u.name}}<Check v-if="u.id===current.id" aria-hidden="true"/>
          </button>
        </div>
        <section v-if="issue" class="panel error">modules/{{current.id}}/module.json　{{issue}} <button class="secondary" @click="load">重新載入</button></section>
        <div v-else class="feature-wrap">
          <section class="tool-space" :aria-label="current.name">
            <component :is="panels[current.id]" :key="current.id" :spec="spec" :unit="current" :api="api" :has-guide="list.length>0" @copy="copy" @guide="openGuide(current.id)" @error="flash($event,true)"/>
          </section>
          <div class="return-step"><button class="link" @click="returnToLesson"><CheckCircle2/>回到本步打勾</button></div>
          <div class="empty-guide">
            <span class="guide-symbol" aria-hidden="true"><BookOpen/></span>
            <h2>開始開發「{{current.name}}」</h2>
            <p>到「課程模式 → 實作百寶袋 → {{current.name}}」查看提示詞。<br>在 Codex 開啟 <b>PocketElfStarter</b>，貼上提示詞，從 <code>{{modulePath}}</code> 開發。<br>更新程式後，功能就會出現在這裡。</p>
            <button type="button" class="primary" @click="openGuide(current.id,true)">前往實作百寶袋看提示詞<ArrowRight/></button>
          </div>
        </div>
      </template>
    </template>
    <template v-else>
      <div class="heading guide-title"><h1>{{current.name}}</h1><button class="primary" @click="change('dev')">前往學員開發模式<ArrowRight/></button></div>
      <div class="lesson">
        <section class="panel steps" ref="stepList">
          <div class="row"><h3>實作步驟</h3><span class="muted">{{count(current.id)}} / {{list.length}}</span></div>
          <template v-for="(l,j) in list" :key="j">
            <h4 v-if="current.id==='line' && (j===0||j===4)" class="line-phase">{{j===0?'本機模擬':'傳給自己的 LINE'}}</h4>
            <button :class="{here:step===j}" @click="step=j">
            <i :class="{checked:marked(j)}"><Check v-if="marked(j)"/><template v-else>{{j+1}}</template></i>{{l.title}}
            </button>
          </template>
          <div v-if="supplementary.length" class="guide-extras">
            <h3>補充提示詞</h3>
            <button v-for="key in supplementary" class="link" :data-open="key" :key="key" @click="reference=key">{{promptNames[key]}}</button>
          </div>
        </section>
        <section class="panel lesson-detail" :class="{afternoon:part.text}">
          <div class="lesson-meta"><span class="label">第 {{step+1}} 步</span><span>{{sources[current.id][step]}}</span></div>
          <h2>{{part.title}}</h2><p>{{part.goal}}</p>
          <template v-if="lessonText">
            <div class="row prompt-heading"><h3><BookMarked/>給 Codex 的提示詞</h3><button class="primary" aria-haspopup="dialog" @click="reference='step'"><BookOpen/>查看提示詞</button></div>
            <div class="prompt">
              <dl class="develop-here">
                <dt><FolderCode/>開發位置</dt>
                <dd>在 Codex 開啟 <b>PocketElfStarter</b>，貼上完整提示詞，讓它從 <code>{{modulePath}}</code> 接著開發。</dd>
                <dt><PanelsTopLeft/>試用位置</dt>
                <dd><strong>學員開發模式</strong><ChevronRight/><strong>{{current.name}}</strong><ChevronRight/>四個工具按鈕下方</dd>
              </dl>
              <div class="prompt-summary">{{part.summary||part.prompt}}</div>
            </div>
            <aside v-if="part.tryIt" class="line-try"><b>自己試一次</b><p>{{part.tryIt}}</p></aside>
            <p v-if="current.id==='bank'" class="project-source">本步核對　{{['案件首頁','發函清單','Excel 或 PDF 任選一種','臺銀即期收盤_20261228.csv','攤還示例.csv','原平台明細表範本.xlsx'][step]}}</p>
            <figure v-if="current.id==='todo'" class="todo-result">
              <figcaption>第 {{step+1}} 步成果範例<span>請到「學員開發模式」試用自己做的清單</span></figcaption>
              <div v-html="todoPreview(step+1)"/>
            </figure>
          </template>
          <h3>完成後檢查</h3><ul><li v-for="item in part.checks" :key="item">{{item}}</li></ul>
          <div class="row lesson-actions"><label class="step-complete"><input ref="finishInput" :key="current.id+step" type="checkbox" :checked="marked(step)" :disabled="saving" @change="mark($event.target)">本步完成</label>
          <button v-if="step+1<list.length" class="link" @click="step++">下一步<ArrowRight/></button></div>
        </section>
      </div>
    </template>
    <footer v-if="mode==='course'">百寶袋小精靈　學員開發版　<span>課程練習請使用虛構資料，勿在提示詞中填入個資或金鑰。</span></footer>
  </main>
    </v-main>
  </v-layout>
  <v-dialog v-model="help" max-width="580"><div class="dialog">
    <h2>用 Codex 接著開發</h2>
    <p>先將 ZIP 完整解壓縮。用 Codex 開啟含 AGENTS.md、modules 和 materials 的那一層資料夾。</p>
    <button class="secondary" data-open="start" @click="help=false;reference='start'"><ClipboardCopy/>查看啟動與建置檢查提示詞</button>
    <h3>簡報練習</h3>
    <div class="actions prompt-links">
      <button v-for="key in ['schedule','brief','life','sum','pay']" :key="key" class="link" :data-open="key" @click="help=false;reference=key">{{promptNames[key]}}</button>
    </div>
    <h3>課程模式</h3><p>在「實作百寶袋」選一項工具和步驟，按「查看提示詞」，讀完後按「複製提示詞」，貼回同一個 Codex 專案。確認結果後再勾選「本步完成」。</p>
    <h3>學員開發模式</h3><p>四個按鈕下方顯示自己開發的功能。還沒動工時，按「前往實作百寶袋看提示詞」就會開啟這項工具的課程。</p>
    <h3>Line@ 發送</h3><p>按右上角綠色對話泡泡，輸入自己的 Channel access token 和 Your user ID。選文字卡或資訊卡，確認內容後再發送。Line@ 串接前四步在電腦模擬。第五步起，用這個視窗傳給自己的手機。</p>
    <button class="primary" @click="help=false">知道了</button>
  </div></v-dialog>
  <v-dialog :model-value="!!reference" @update:model-value="reference=''" max-width="820">
    <div v-if="reference" class="dialog prompt-reader">
      <h2>{{reference==='step'?'第 '+(step+1)+' 步　'+part.title:promptNames[reference]}}</h2>
      <p v-if="reference==='step'">請貼到 Codex 的 <b>PocketElfStarter</b> 專案，從 <code>{{modulePath}}</code> 開發。<br>完成後到「學員開發模式 → {{current.name}}」四個工具按鈕下方試用，再回本步打勾。</p>
      <p v-else>{{practiceGuide(reference,current)}}</p>
      <textarea aria-label="完整提示詞" readonly :value="readerText"/>
      <div class="actions"><button class="primary" :data-copy="reference==='step'?current.id+'-'+(step+1):reference" @click="copyReader"><ClipboardCopy/>複製提示詞</button><button class="secondary" @click="reference=''">關閉</button></div>
    </div>
  </v-dialog>
  <v-dialog :model-value="!!info" @update:model-value="info=null" max-width="520"><div v-if="info" class="dialog"><span class="label">{{info.time}}</span><h2>{{info.title}}</h2><p>{{info.detail}}</p><button class="primary" @click="info=null">返回課表</button></div></v-dialog>
  <v-dialog :model-value="!!manual" @update:model-value="manual=''" max-width="600"><div class="dialog"><h2>請手動複製提示詞</h2><textarea readonly rows="7" :value="manual" @focus="$event.target.select()"/><button class="primary" @click="manual=''">關閉</button></div></v-dialog>
  <div v-if="notice" role="status" class="toast" :class="{bad:failure}">{{notice}}</div>
</template>
