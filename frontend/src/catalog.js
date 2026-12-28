export const units = [
  {id:'bank', name:'銀行函證管理', purpose:'六步完成收函、換匯、拆分及匯出', example:'我想登記銀行函證，欄位有公司名稱、銀行名稱、函號、發函日、回函狀態。', fields:['公司名稱','銀行名稱','函號','發函日','回函狀態']},
  {id:'veil', name:'去識別化工具', purpose:'設定替代代碼，檢查分享內容', example:'建立去識別化規則表，欄位有原始欄名、資料類型、取代方式、替代代碼、備註。', fields:['原始欄名','資料類型','取代方式','替代代碼','備註']},
  {id:'todo', name:'待辦事項工具', purpose:'分派工作，追蹤期限與進度', example:'我要一張待辦清單，欄位有工作名稱、負責人、截止日、優先順序、狀態。', fields:['工作名稱','負責人','截止日','優先順序','狀態']},
  {id:'line', name:'Line@串接', purpose:'模擬待辦操作，傳送提醒給自己', example:'先用模擬訊息測試 Line@，欄位有模擬使用者、收到訊息、指令、回覆內容。', fields:['模擬使用者','收到訊息','指令','回覆內容']},
]
export const courseHome = 'https://slide-1229-production.up.railway.app/'
export const slides = [
  {name:'上半場簡報',url:'https://office-ai-1229-taipei.olivename19.chatgpt.site/#/s01-cover'},
  {name:'下半場簡報',url:courseHome+'slide02/'},
]
export const agenda = [
  {time:'09:00–09:40',title:'AI科技發展與事務所應用',detail:'從產業案例看事務所的工作流程，認識教育部訪查平台如何排程及發送通知。'},
  {time:'09:40–10:00',title:'ChatGPT與Codex設定教學',detail:'解壓縮百寶袋，讓 Codex 開啟含 AGENTS.md 的專案資料夾，試著啟動這個程式。'},
  {time:'10:00–11:30',title:'銀行函證管理平台實作',guide:'bank'},
  {time:'11:30–12:00',title:'資訊安全與去識別化',guide:'veil'},
  {time:'13:00–13:20',title:'Line@串接應用實例',detail:'觀察加退保、薪資發放、印花稅及財稅簽檢查的通知情境，找出需要人工確認的步驟。'},
  {time:'13:20–13:40',title:'AI小學堂',detail:'練習向 AI 說明目標、提供範例並列出驗收條件。'},
  {time:'13:40–14:30',title:'待辦事項工具實作',url:courseHome+'slide02/#p1'},
  {time:'14:30–16:00',title:'Line@官方帳號實作',url:courseHome+'slide02/#p7'},
]

export function splitFields(text) {
  return text.split(/[、,，;；\n|｜]+/u).map(s=>s.trim()).filter(Boolean)
}

export function fieldError(arr) {
  if (!arr.length || arr.length>12) return '請列出 1 到 12 個欄位。'
  if (arr.some(f=>Array.from(f).length>24||/[\x00-\x1f]/.test(f)||['__proto__','constructor','prototype'].includes(f))) return '每個欄名最多 24 字，請避開控制字元或保留字。'
  if (new Set(arr).size!==arr.length) return '有重複欄位，請修改欄名。'
  return ''
}

// A transparent local shortcut for the first blank form. Codex handles business logic.
export function suggest(text, unit) {
  const explicit=text.match(/(?:欄位|欄名|欄目|表頭)(?:名稱)?\s*(?:包含|包括|需要|要有|有|如下|是|為|設為)?\s*[：:]?\s*([^。！？!?\n；;]+)/u)
  if (explicit) {
    const arr=splitFields(explicit[1].replace(/以及|還有|和|與/g,'、'))
    if (arr.length && !fieldError(arr)) return {fields:arr, source:'依照提示詞的欄位清單'}
  }
  const dict=[...unit.fields,'客戶名稱','客戶','公司','銀行','統一編號','統編','幣別','帳號末五碼','函證編號','回函日期','回函日','帳列金額','金額','截止日期','到期日','期限','優先級','優先度','狀態','負責人','工作項目','事項','項目','經辦人','類別','日期','進度','指令','回覆','備註']
  let left=text
  const found=[]
  for (const word of [...new Set(dict)].sort((a,b)=>b.length-a.length)) {
    const at=left.indexOf(word)
    if (at<0) continue
    found.push([at,word])
    left=left.replaceAll(word,' '.repeat(word.length))
  }
  if (found.length>=2 && found.length<=12) return {fields:found.sort((a,b)=>a[0]-b[0]).map(f=>f[1]),source:'依照提示詞的關鍵字'}
  return {fields:[...unit.fields],source:'使用本課建議欄位，可直接調整'}
}

export function handoff(u, task, step='') {
  return [
    '請先讀專案根目錄的 AGENTS.md，在現有百寶袋的「'+u.name+'」模組內開發。'+step,
    '程式入口是 modules/'+u.id+'/Panel.vue，先確認同目錄的 module.json 是否已存在。教材在 materials/'+u.id+'/，請參考開發任務.md。',
    '在「學員開發模式」四個工具按鈕下方實作這項功能。',task,
    '保留其他模組、課程模式和已有練習資料。只用虛構資料，完成後依 AGENTS.md 重新建置，幫我開啟更新後的程式，先讓我驗收，再引導我回到原本步驟自行勾選「本步完成」。'
  ].join('\n')
}
