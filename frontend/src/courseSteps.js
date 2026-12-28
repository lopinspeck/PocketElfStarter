import morning from './lessons.json' with {type:'json'}
import shared from './shared-prompts.json' with {type:'json'}
import {todoSteps,lineSteps,returnHint} from './afternoon.js'
import {extras} from './supportPrompts.js'

// 保留上半場原講義，另外指明在學員版裡的實作位置。
export const lessons={...morning,todo:todoSteps,line:lineSteps}
const appleNote='如果是 macOS，請以專案內 Start.sh 的檢查及建置方式取代下文的 Windows 指令，開啟本專案的 Mac 程式。'
const target=unit=>`目前的工作目錄就是 PocketElfStarter。不要另建同名專案，請在 modules/${unit.id}/Panel.vue 接續實作。選「學員開發模式 → ${unit.name}」後，功能要出現在四個工具按鈕下方的區塊。保留課程、其他模組、已完成的功能與資料。`
export function stepText(unit,i){
  const lesson=lessons[unit.id][i]
  return lesson.text || [target(unit),appleNote,lesson.prompt,returnHint(unit.name,i+1)].join('\n\n')
}

export const sources={
  bank:['上半場 P53、59','上半場 P54、60','上半場 P55、61','上半場 P56、62','上半場 P57、63','上半場 P58、64'],
  veil:Array(10).fill('上半場 P71–78 課後實作'),
  todo:[32,34,35,37,38,39].map(n=>'下半場 P'+n),
  line:[44,45,47,49].map(n=>'下半場 P'+n)
}
export const supporting={
  start:'上半場 P40　課前環境檢查',schedule:'上半場 P46　排程預演',
  brief:'上半場 P50　釐清需求',life:'上半場 P51　生活財務長原型',
  sum:'上半場 P68　虛構金額試算',pay:'上半場 P76　整理虛構薪資',
  bq:'P52　快速開始六步',bfix2:'P54　修正 Excel 選檔',bfix3:'P55　修正獨立匯入與配對',
  vq:'十步合併版',open:'P26　打開原專案',maintain:'P41　核對待辦清單',cloud:'P71　串接雲端資料庫'
}
export const resources={bank:['bq','bfix2','bfix3'],veil:['vq','sum','pay'],todo:['open','maintain'],line:['cloud']}
export function supportingText(key,unit){
  if(extras[key])return extras[key].text
  if(key==='start')return [appleNote,shared.start].join('\n\n')
  if(['bq','bfix2','bfix3','vq'].includes(key)){
    const next = key==='bfix2'?2:key==='bfix3'?3:0
    const confirm = next?returnHint(unit.name,next):
      `請讓我逐步試用，再回到「課程模式 → 實作百寶袋 → ${unit.name}」逐步檢查並自行勾選完成。`
    return [target(unit),appleNote,shared[key],confirm].join('\n\n')
  }
  return shared[key]
}
