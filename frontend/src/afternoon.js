import stages from './afternoon.json' with {type:'json'}

// 簡報與學員版使用同一份步驟，不從學員的工作資料組合提示詞。
export function returnHint(name,step){
  return `試用後請引導我回到「課程模式 → 實作百寶袋 → ${name} → 第 ${step} 步」核對結果，由我勾選「本步完成」。不要替我打勾。`
}
export function lessonText(c){
  const todo = c.unit === 'todo'
  return [
    `目前的工作目錄就是 PocketElfStarter。請直接接續現有專案，不另建同名資料夾。先讀 AGENTS.md 和 materials/${c.unit}/開發任務.md，只做「${c.label}」第 ${c.step} 步「${c.title}」。`,
    `請從 modules/${c.unit}/Panel.vue 開始，在「學員開發模式」選「${c.label}」後，實際功能要出現在四個工具按鈕下方的區塊。保留「課程模式」的提示詞、其他模組與原有資料。`,
    '',
    c.prompt,
    c.detail || '請在本機離線模擬，沿用待辦的固定編號。不要連線或傳送真實訊息。',
    ...(!todo && c.step>=5 ? ['只把待辦草稿交給現有發送視窗。請用模擬的連線和發送結果測試，不讀取真實權杖、不連線、不傳送訊息。帳號資料只由我在原本的設定視窗填寫，「確認發送」只能由我按。'] : []),
    ...(todo ? ['版面參考課程模式的深色清單範例。資料與件數要來自實際操作，請勿把示意畫面直接當成功能。'] : []),
    '',
    '請用教材中的虛構資料，在獨立測試資料夾確認以下結果',
    ...c.checks.map(item=>'・'+item),
    '',
    '依專案說明測試並重新建置。請幫我打開更新後的程式，告訴我要按哪裡才能驗收。請保留原來的工作和進度。',
    returnHint(c.label,c.step)
  ].join('\n')
}
export const afternoon=stages.map(c=>({...c,text:lessonText(c)}))
export const todoSteps=afternoon.filter(c=>c.unit==='todo')
export const lineSteps=afternoon.filter(c=>c.unit==='line')
