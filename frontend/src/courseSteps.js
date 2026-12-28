import morning from './lessons.json' with {type:'json'}
import shared from './shared-prompts.json' with {type:'json'}
import {todoSteps,lineSteps,returnHint} from './afternoon.js'
import {extras} from './supportPrompts.js'

// 保留上半場原講義，另外指明在學員版裡的實作位置。
export const lessons={...morning,todo:todoSteps,line:lineSteps}
const appleNote='如果是 macOS，請以專案內 Start.sh 的檢查及建置方式取代下文的 Windows 指令，開啟本專案的 Mac 程式。'
const bankBackup='查價測試請直接用 materials/bank/bot-close.json 模擬課程站回應，格式見「六步驗收與報表規格.md」第四步。先核對 from、through 和 columns，再從 quotes["YYYY-MM-DD"][幣別] 讀取 [本行即期買入, 本行即期賣出]。請從查價入口測試。若臺銀回應 HTTP 200，網頁標題是 Challenge Validation 且沒有牌告表，應辨識為要求驗證，改查課程站備份。確認 2026/12/28 美元均價為 33.0350，12/27 回查到 12/24，12/31 超出備份範圍時保留原值與日期。請實際跑過這份樣本，勿拿它充當連線成功的結果。'
export const panelPath=unit=>'modules/'+unit.id+'/Panel.vue'
export function practiceGuide(key,unit){
  const guides={
    start:'貼到 Codex 的 PocketElfStarter 專案，檢查開發環境並開啟程式。這一步保留原有實作。',
    schedule:'在 Codex 指定 PocketElfStarter 的 materials/todo 資料夾，用裡面的「範例任務.csv」預演。結果會顯示在對話中。',
    brief:'貼到新的 AI 對話，逐題討論記帳需求。這一步只整理想法。',
    life:'另開「生活財務長」練習專案，貼上需求並確認後再做手機原型。四項工具繼續留在 PocketElfStarter。',
    sum:'貼到 AI 對話，用三個虛構金額試算公式。可以在 Excel 的 B5 核對。',
    pay:'這是一次性的整表練習。只附上已核對的虛構替換稿和空白清冊。要把功能做進專案，請用「去識別化工具」第 6 步。',
    open:'貼到 Codex 的 PocketElfStarter 專案，請它開啟原程式，再到「課程模式 → 實作百寶袋 → 待辦事項工具」。',
    maintain:'在 Codex 開啟原本的 PocketElfStarter，核對「學員開發模式 → 待辦事項工具」下方的三筆練習資料。',
  }
  return guides[key] || '貼到 Codex 的 PocketElfStarter 專案。從 '+panelPath(unit)+' 接續，在「學員開發模式 → '+unit.name+'」四個工具按鈕下方試用。'
}
const target=unit=>`目前的工作目錄就是 PocketElfStarter。不要另建同名專案，請在 ${panelPath(unit)} 接續實作。選「學員開發模式 → ${unit.name}」後，功能要出現在四個工具按鈕下方的區塊。保留課程、其他模組、已完成的功能與資料。`
export function stepText(unit,i){
  const lesson=lessons[unit.id][i]
  const backup=unit.id==='bank'&&i===3?bankBackup:''
  return lesson.text || [target(unit),appleNote,lesson.prompt,backup,returnHint(unit.name,i+1)].filter(Boolean).join('\n\n')
}

export const sources={
  bank:['上半場 P53、59','上半場 P54、60','上半場 P55、61','上半場 P56、62','上半場 P57、63','上半場 P58、64'],
  veil:Array(10).fill('上半場 P71–78 課後實作'),
  todo:[32,34,35,37,38,39].map(n=>'下半場 P'+n),
  line:['44','45–46','47–48','49–50','51–64','65','66','67–69'].map(n=>'下半場 P'+n)
}
export const supporting={
  start:'上半場 P40　課前環境檢查',schedule:'上半場 P46　排程預演',
  brief:'上半場 P50　釐清需求',life:'上半場 P51　生活財務長原型',
  sum:'上半場 P68　虛構金額試算',pay:'上半場 P76　整理虛構薪資',
  bq:'P52　快速開始六步',bfix2:'P54　修正 Excel 選檔',bfix3:'P55　修正獨立匯入與配對',
  vq:'十步合併版',open:'P26　打開原專案',maintain:'P41　核對待辦清單'
}
export const resources={bank:['bq','bfix2','bfix3'],veil:['vq','sum','pay'],todo:['open','maintain'],line:[]}
export function supportingText(key,unit){
  if(extras[key])return extras[key].text
  if(key==='start')return [appleNote,shared.start].join('\n\n')
  if(['bq','bfix2','bfix3','vq'].includes(key)){
    const next = key==='bfix2'?2:key==='bfix3'?3:0
    const confirm = next?returnHint(unit.name,next):
      `請讓我逐步試用，再回到「課程模式 → 實作百寶袋 → ${unit.name}」逐步檢查並自行勾選完成。`
    return [target(unit),appleNote,shared[key],key==='bq'?bankBackup:'',confirm].filter(Boolean).join('\n\n')
  }
  return shared[key]
}
