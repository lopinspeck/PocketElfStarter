import test from 'node:test'
import assert from 'node:assert/strict'
import {units,agenda,suggest,fieldError,handoff} from './catalog.js'
import {lessons,resources,stepText,supportingText} from './courseSteps.js'
import prompts from './shared-prompts.json' with {type:'json'}
import {readFileSync} from 'node:fs'
test('銀行六步及去識別化十步使用完整講義提示詞',()=>{
  for (const [unit,code] of [['bank','b'],['veil','v']]) {
    const handbook=readFileSync(new URL('../../materials/'+unit+'/課程提示詞.txt',import.meta.url),'utf8').replaceAll('\r\n','\n')
    lessons[unit].forEach((item,i)=>{
      assert.equal(item.prompt,prompts[code+(i+1)])
      assert.ok(item.summary && item.prompt.includes('AGENTS.md') && item.prompt.includes('Build.ps1'))
      assert.ok(handbook.includes(item.prompt))
    })
    assert.ok(handbook.includes(prompts[code+'q']))
  }
  assert.match(prompts.b2,/只做 Excel 預覽/)
  assert.match(prompts.b3,/各自獨立匯入/)
  assert.match(prompts.b4,/臺銀自動帶入/)
  assert.match(prompts.b5,/3,886,364/)
  assert.match(prompts.b6,/17 欄/)
  assert.match(prompts.b6,/25 欄/)
  for(const k of ['各自獨立匯入','臺銀自動帶入','3,886,364','原平台明細表範本.xlsx','銀行借款明細表'])assert.ok(prompts.bq.includes(k))
  assert.match(prompts.b6,/56 筆/)
  for(const [id,need] of Object.entries({
    b2:['Z999999','B10','D10','分行代碼'],b3:['重新檢查代碼及表頭'],
    b4:['指定試算日','33.0350','1,651,750','實際牌告日','七個日曆日','人工採用日','驗證頁','課程站備份','downloads/bot-close.json'],
    b5:['113/02/31','放款日晚於到期日','115/12/15','已過'],
    b6:['61,916,243','103,434,975','逐幣採用日']
  }))for(const term of need){
    assert.ok(prompts[id].includes(term),id+' missing '+term)
    assert.ok(prompts.bq.includes(term),'bq missing '+term)
  }
  assert.ok(prompts.start.includes('臺銀即期收盤_20261228.csv'))
  assert.ok(prompts.bfix2.includes('Z999999'))
  assert.match(prompts.pay,/E7:H7/)
  assert.match(prompts.v10,/舊 .vkey/)
})
test('四個獨立模組，教材與提示範例一致',()=>{
  assert.deepEqual(units.map(u=>u.id),['bank','veil','todo','line'])
  for(const u of units) {
    const kit=JSON.parse(readFileSync(new URL('../../materials/'+u.id+'/module.json',import.meta.url),'utf8'))
    assert.deepEqual(suggest(u.example,u).fields,kit.fields)
    assert.equal(kit.id,u.id)
    assert.ok(handoff(u,'測試').includes('modules/'+u.id+'/Panel.vue'))
  }
})
test('課表保留八堂課，四項工具共用課程進度，下半場實作開啟簡報',()=>{
  assert.equal(agenda.length,8)
  assert.deepEqual(Object.keys(lessons),units.map(u=>u.id))
  assert.deepEqual(agenda.filter(r=>r.guide).map(r=>r.guide),['bank','veil'])
  assert.deepEqual(units.map(u=>lessons[u.id].length),[6,10,6,8])
  assert.ok(Object.values(lessons).flat().every(s=>s.title && s.goal && s.checks.length))
  const practice=agenda.filter(r=>r.url)
  assert.deepEqual(practice.map(r=>[r.title,new URL(r.url).hash]),[
    ['待辦事項工具實作','#p1'],['Line@官方帳號實作','#p7']
  ])
})
test('學員複製的提示詞指向自己的工具，試用後回到原步驟打勾',()=>{
  for(const unit of units){
    const path='modules/'+unit.id+'/Panel.vue'
    lessons[unit.id].forEach((lesson,i)=>{
      const text=stepText(unit,i)
      assert.ok(text.includes('PocketElfStarter') && text.includes(path),lesson.title)
      assert.ok(text.includes('學員開發模式') && text.includes('四個工具按鈕下方'),lesson.title)
      assert.ok(text.includes('實作百寶袋 → '+unit.name+' → 第 '+(i+1)+' 步'),lesson.title)
      assert.ok(text.includes('本步完成'),lesson.title)
    })
    const shortcuts={bank:['bq','bfix2','bfix3'],veil:['vq','vfix']}
    for(const key of shortcuts[unit.id]||[])assert.ok(supportingText(key,unit).includes(path),key)
  }
})
test('去識別化分步、合併及舊版修正都能在原專案使用隨附教材',()=>{
  const veil=units.find(u=>u.id==='veil')
  const file=name=>new URL('../../materials/veil/'+name,import.meta.url)
  const text=name=>readFileSync(file(name),'utf8').replaceAll('\r\n','\n').trim()
  const offline=text('課程提示詞.txt')
  const setup=supportingText('start',veil)
  assert.ok(offline.includes(setup))
  for(const name of ['測試115薪資清冊-公司版_100人.xlsx','測試115人事資料表_100人.xlsx','舊版修正提示詞.txt']){
    assert.ok(setup.includes(name) && readFileSync(file(name)).length>0,name)
  }
  const names=text('關鍵字_100位姓名.txt').split('\n')
  const full=text('關鍵字_100位姓名及員編與公司名.txt').split('\n')
  assert.equal(new Set(names).size,100)
  assert.equal(new Set(full).size,201)
  assert.ok(names.every(n=>full.includes(n)) && full.includes('範例股份有限公司'))
  const steps=lessons.veil.map((_,i)=>stepText(veil,i))
  for(const p of steps)assert.ok(offline.includes(p))
  assert.match(steps[1],/無表頭/)
  assert.match(steps[3],/300 處[\s\S]*401 處/)
  assert.match(steps[5],/選用[\s\S]*333,000/)
  assert.match(steps[9],/70,317,685/)
  for(const key of ['vq','vfix']){
    assert.ok(resources.veil.includes(key))
    const prompt=supportingText(key,veil)
    assert.ok(offline.includes(prompt) && prompt.includes('四個工具按鈕下方') && prompt.includes('本步完成'))
    assert.ok(prompt.includes('一般文件') && prompt.includes('季度薪資清洗') && prompt.includes('401 處'))
  }
  assert.equal(text('舊版修正提示詞.txt'),supportingText('vfix',veil))
})
test('輸入自訂欄位、關鍵字與空白原型的檢查',()=>{
  assert.deepEqual(suggest('我要欄位：代碼、出差日期和事由。',units[2]).fields,['代碼','出差日期','事由'])
  assert.deepEqual(suggest('記錄工作名稱與到期日',units[2]).fields,['工作名稱','到期日'])
  for(const invalid of [[],['姓名','姓名'],['A'.repeat(25)],['__proto__']]) assert.ok(fieldError(invalid))
})

test('銀行第四步和快速開始提供可直接驗證的課程站匯率樣本',()=>{
  const bank=units.find(u=>u.id==='bank')
  const file='materials/bank/bot-close.json'
  const sample=JSON.parse(readFileSync(new URL('../../'+file,import.meta.url),'utf8'))
  for(const prompt of [stepText(bank,3),supportingText('bq',bank)]){
    assert.ok(prompt.includes(file))
    assert.ok(prompt.includes('Challenge Validation'))
    assert.ok(prompt.includes('quotes["YYYY-MM-DD"][幣別]'))
  }
  assert.deepEqual(sample.columns,['本行即期買入','本行即期賣出'])
  assert.ok(sample.from<='2026-12-24' && sample.through==='2026-12-28')
  assert.deepEqual(sample.quotes['2026-12-28'].USD,[32.985,33.085])
  assert.deepEqual(sample.quotes['2026-12-24'].USD,[32.995,33.095])
  for(const d of ['25','26','27'])assert.equal(sample.quotes['2026-12-'+d],undefined)
})
