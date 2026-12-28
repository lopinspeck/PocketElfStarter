// Read-only lesson illustrations shared with the slide deck. No app data or input is used.
export const exampleTasks=[
  {id:1,title:'整理甲公司回函',owner:'小禾',category:'函證',priority:'中',day:'昨天',time:'17:00',status:'待處理'},
  {id:2,title:'覆核乙公司申報資料',owner:'小禾',category:'申報',priority:'高',day:'今天',time:'15:00',status:'進行中'},
  {id:3,title:'歸檔會議紀錄',owner:'未指派',category:'行政',priority:'低',day:'未訂期限',time:'',status:'待處理'}
]

const symbols={
  list:'M9 6h12M9 12h12M9 18h12M3 5l1 1 2-2M3 11l1 1 2-2M3 17l1 1 2-2',
  date:'M4 5h16v16H4zM4 10h16M8 3v4m8-4v4M8 14h2m4 0h2m-8 3h2',
  clock:'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18M12 7v5l3 2',
  user:'M12 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8M4 21a8 7 0 0 1 16 0',
  down:'M6 9l6 6 6-6', add:'M5 12h14M12 5v14', check:'M4 12l5 5L20 6',
  edit:'M4 16L16 4l4 4L8 20H4zM14 6l4 4', trash:'M4 6h16M6 6l1 15h10l1-15M9 6V3h6v3M10 10v7m4-7v7',
  arrow:'M12 20V4m-6 6 6-6 6 6',close:'M6 6l12 12M6 18 18 6'
}
const icon=k=>`<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" viewBox="0 0 24 24"><path d="${symbols[k]}"/></svg>`
const chip=i=>`<i class="pe-chip pe-color-${i}"></i>`
const link=(symbol,title,n,active=false)=>`<div class="pe-link${active?' pe-active':''}">${symbol}${title}<span>${n}</span></div>`
const filter=(text,applied=false)=>`<span class="pe-filter${applied?' pe-on':''}">${text}${icon(applied?'close':'down')}</span>`
const tabs=(names,chosen=0)=>`<div class="pe-tabs">${names.map((t,i)=>`<span class="${chosen===i?'pe-picked':''}">${t}</span>`).join('')}</div>`

function sidebar(step){
  const statuses=step>=3 && step!==4
  const first=link(icon('list'),'全部工作',step===1?1:3,![2,4,7].includes(step))
  const dates=statuses?link(icon('date'),'今天到期',1,step===7)+(step>=6?link(icon('clock'),'已逾期',1):''):''
  const groups=step===7?'':step>=4?
    `<div class="pe-group">${icon('down')}工作分類</div>`+exampleTasks.map(t=>link(chip(t.id),t.category,1,step===4 && t.id===2)).join(''):
    step>=2?`<div class="pe-group">${icon('down')}負責人</div>`+link(icon('user'),'小禾',2,step===2)+link(icon('user'),'未指派',1):''
  return `<div class="pe-side">${first}${dates}${groups}</div>`
}
function toolbar(step){
  const plus=`<span class="pe-plus">${icon('add')}新增工作</span>`
  const tools={
    1:tabs(['工作清單']),
    2:filter('小禾',true)+'<span class="pe-results">找到 2 件工作</span>',
    3:filter('負責人')+tabs(['依期限排序','今天到期 1']),
    4:filter('申報',true)+filter('高優先',true)+'<span class="pe-clear">清除篩選</span>',
    5:filter('負責人')+filter('優先順序')+tabs(['全部 3','未完成 2','已完成 1']),
    6:filter('負責人')+filter('優先順序')+tabs(['全部 3','未完成 3','已完成 0']),
    7:filter('今天到期',true)+filter('未完成',true)+'<span class="pe-results">找到 1 件工作</span>'
  }
  return `<div class="pe-bar">${tools[step]}${plus}</div>`
}
function workRow(t,step){
  const completed=step===5 && t.id===1
  const detail=step>=4 ? `<div class="pe-tags">${chip(t.id)}${t.category}<span>${t.priority}優先</span>${completed?'<span class="pe-finished">今天 14:20 完成</span>':''}</div>` : ''
  const name=`<div class="pe-name"><span class="pe-num">#${t.id}</span><div><div class="pe-title">${t.title}</div>${detail}</div></div>`
  const owner=t.id===3?`<i class="pe-avatar pe-blank">${icon('user')}</i>未指派`:'<i class="pe-avatar">禾</i>小禾'
  const due=`<div class="pe-when">${t.day} ${t.time}${step>=6 && t.time?`<span class="pe-when-${t.id}">${t.id===1?'已逾期':'今天到期'}</span>`:''}</div>`
  const status=completed?'已完成':t.status
  const mark=`<div class="pe-state pe-state-${completed?3:t.status==='進行中'?2:1}"><i>${completed?icon('check'):''}</i>${status}</div>`
  return `<div class="pe-grid pe-record">${name}${step>=2?`<div class="pe-user">${owner}</div>`:''}${step>=3?due:''}${step>=5?mark:''}${step===1?`<div class="pe-edit">${icon('edit')}改名 ${icon('trash')}刪除</div>`:''}</div>`
}

// 0 是完整清單，1–6 是逐步成果，7 是 LINE 串接前的查詢。
export function todoPreview(view=0){
  const step=view||6
  const visible=exampleTasks.filter(t=>{
    if(step===1)return t.id===1
    if(step===2)return t.owner==='小禾'
    if(step===4)return t.category==='申報' && t.priority==='高'
    if(step===7)return t.day==='今天' && t.status!=='已完成'
    return true
  })
  const labels=['工作名稱']
  if(step===1)labels.push('管理')
  if(step>=2)labels.push('負責人')
  if(step>=3)labels.push('截止時間 '+icon('arrow'))
  if(step>=5)labels.push('狀態')
  const footer=step===1?'<div class="pe-confirm"><span>刪除「整理甲公司回函」？</span><span>取消</span><span>刪除</span></div>':
    step===4?'<div class="pe-result-count">符合條件 <strong>1</strong> 件　／　全部 3 件</div>':''
  return `<div class="pe-demo" data-example="${step}" aria-label="深色待辦清單範例">
    <div class="pe-view">
      ${sidebar(step)}
      <div class="pe-list">${toolbar(step)}
        <div class="pe-grid pe-head">${labels.map(label=>`<div>${label}</div>`).join('')}</div>
        ${visible.map(t=>workRow(t,step)).join('')}
        ${footer}
      </div>
    </div>
  </div>`
}
