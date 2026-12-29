# 百寶袋小精靈　學員開發版

[下載學員專案 ZIP](https://github.com/lopinspeck/PocketElfStarter/releases/latest/download/PocketElfStarter.zip)　·　[簡報首頁](https://slide-1229-production.up.railway.app/)　·　[上半場](https://office-ai-1229-taipei.olivename19.chatgpt.site/#/s01-cover)　·　[下半場](https://slide-1229-production.up.railway.app/slide02/)

這份專案有兩種模式。**課程模式**提供簡報、範例、提示詞和進度。**學員開發模式**用來試用你和 Codex 做好的功能。下載後會有一套能執行的桌面程式和完整原始碼，四個實作區留給你在課堂上開發。

## 第一次上課

1. 完整解壓縮。用 Codex 開啟 `PocketElfStarter`，確認同一層有 `AGENTS.md`、`frontend`、`modules` 和 `materials`。上半場已經使用過的學員請沿用原資料夾。
2. 把下面這段話貼給 Codex，讓它檢查開發環境並開啟程式。

> 請先讀目前資料夾的 AGENTS.md。幫我檢查這份 PocketElfStarter 能否啟動與重新建置。若缺少開發工具，請使用專案附的環境準備腳本。請打開這份程式，告訴我怎麼找到「課程模式 → 實作百寶袋」，保留我的進度，先不要實作任何工具。

3. 在「課程模式 → 實作百寶袋」選一項工具。選步驟，按「查看提示詞」，看過完整內容後按「複製提示詞」，貼回**同一個 Codex 專案**。
4. 請 Codex 打開更新後的程式。切到「學員開發模式」，選剛才的工具，功能就會出現在四個按鈕下方。
5. 試用完成，按「回到本步打勾」，核對「完成後檢查」再自行勾選「本步完成」。查看或複製提示詞都不會把進度算成完成。

## 傳一則 LINE 給自己

程式右上角「本機練習」下方會顯示版本號。按旁邊的綠色對話泡泡，打開「Line@ 發送」。

1. **設定**　到 LINE Developers 選擇自己的 Messaging API 頻道。在「Messaging API」取得 Channel access token，在「Basic settings」取得 Your user ID。貼入兩格，按「檢查連線並繼續」。請先用手機加該官方帳號為好友。
2. **發送測試**　核對收件人，選文字卡或資訊卡。可修改文字、欄位與連結，右側會同步預覽。按「預覽發送」檢查格式，最後按「確認發送」才會真的傳出。

推播給自己只用上面兩個欄位。課堂只傳到自己的手機。連線資料只留在這次程式的記憶體，按「清除連線」或關閉程式就會清除。

「Line@串接」第 1 到 4 步在本機模擬收訊與提醒。第 5 到 8 步會把未完成的待辦帶進這個發送視窗。開發時先用模擬資料測試。要在手機上驗收時，再由你填寫帳號資料並確認發送。

## 實作百寶袋

| 簡報 | 工具 | 步數 | 你會在學員開發模式做出的功能 |
| --- | --- | ---: | --- |
| 上半場 | 銀行函證管理 | 6 | 建案、登記發函、覆核回函、換匯、拆分借款、匯出明細 |
| 上半場 | 去識別化工具 | 10 | 匯入百人清冊，逐格替換，保留 Excel 版面並還原 |
| 下半場 | 待辦事項工具 | 6 | 建立深色清單、分派、設期限、分類、追蹤進度和提醒 |
| 下半場 | Line@串接 | 8 | 本機模擬四步，再連接官方帳號、製作文字卡和資訊卡、核對手機收件 |

四個工具共有 30 步。未開發的工具會帶你回到對應課程。待辦範例使用三筆虛構工作，第一步先新增「整理甲公司回函」，後續再逐一補上欄位。

## 去識別化工具怎麼做

到「課程模式 → 實作百寶袋 → 去識別化工具」選步驟，或在左側選「十步合併版」。在同一份 PocketElfStarter 貼給 Codex，從 `modules/veil/Panel.vue` 接續。到「學員開發模式 → 去識別化工具」的四個按鈕下方試用，再回到課程自行打勾。

1. 在「一般文件」選 `materials/veil/測試115薪資清冊-公司版_100人.xlsx`。每人占八列，第 3 列是編號，保留原版面。
2. 勾選證號、地址，貼上「關鍵字_100位姓名.txt」，核對 300 處。再改貼「關鍵字_100位姓名及員編與公司名.txt」，核對 401 處。
3. 先儲存同批的加密還原檔，再另存 Excel 副本。重新開啟後用同一工具還原，核對 1,900 個公式、302 個合併範圍、年終欄和全年合計 70,317,685 元。

第 6 步是獨立選做的季度清洗。百人清冊可直接到第 7 步。若要整理三人九筆的第一季資料，請另用 114 年教材，核對 37 處、13 組代碼、7 個公式和 333,000 元。操作細節見 [操作步驟與提示詞](materials/veil/操作步驟與提示詞.txt)。

## 六家銀行怎麼核對

電子函證使用禾沐精密 C11 到 C16 共六家。Excel 和 PDF 可各自完成收函與覆核。電子六封共 56 筆，另加入紙本 C3 後才是七封 58 筆。

- 先用 C11 的兩份副本測試錯誤分行代碼和對調欄名。兩份均應停止匯入，原始六份回函不受影響。
- 第四步自動帶入 115/12/28 16:02 的臺銀收盤快照，美元均價 33.0350。這是指定日試算，查核基準日仍為 115/12/31。另可選今日或其他試算日查價。臺銀官網連線受阻時，可在涵蓋日期內讀課程站備份，並保留真實來源和牌告日。手填匯率也要標明來源和採用日。`materials/bank/bot-close.json` 是課程站回應的測試樣本，讓 Codex 在離線時也能核對備份格式。
- 第五步先判斷借款日期是否有效。按剩餘月份估算，核對存款 61,916,243 元及借款 103,434,975 元。完整驗收條件見 materials/bank 下的「六步驗收與報表規格.md」。

## 接續已有實作

請沿用上半場的專案。比對程式右上角「本機練習」下方的版本和[簡報首頁「實作教材」](https://slide-1229-production.up.railway.app/#materials)旁的版本。兩場共用版有 30 步，Line@ 串接有 8 步，去識別化第 10 步是「驗收百人清冊」。

若是上半場獨立版（16 或 26 步）、共用版較舊或缺少百人教材，請先儲存作業並關閉程式。

1. [下載最新版學員專案](https://github.com/lopinspeck/PocketElfStarter/releases/latest/download/PocketElfStarter.zip)，把 `PocketElfStarter.zip` 放在原專案的 `AGENTS.md` 旁，保留壓縮檔。
2. 開啟[下半場第 26 頁](https://slide-1229-production.up.railway.app/slide02/#todo)，把「請 AI 打開上半場用的程式」貼給原專案的 Codex，請它先備份再合併。
3. 重開後核對版本、作業和已勾選的步驟。原有的去識別化工具若出現「第 3 列缺少姓名」，把[舊版修正提示詞](materials/veil/舊版修正提示詞.txt)貼給同一個專案的 Codex。

如果要接續銀行函證的舊版實作，將新版 materials/bank 的課程檔補入原專案同名位置，保留自己調整的回函副本。開啟原專案，用新版「快速開始六步」讓 Codex 盤點舊功能、補強匯入驗證、臺銀查價、逐幣來源與日期、借款日期及底稿。不要以新版空白模組覆蓋原有程式、module.json 或 .local。新版框架讀到舊的四步進度時，會把原本的匯出紀錄對應到第六步。新增的匯率與拆分仍須實作及驗收。

## 下一堂課如何接續

進度與練習紀錄存在 `.local/learning.sqlite`，各模組的程式位於 `modules`。先關閉程式再備份整個專案。下次開啟同一份資料夾即可接著做。

## 需要手動建置時

課程使用 Go、Wails v2、SQLite、Vue 3、Vuetify 和 Vite。重新建置需要 Go 1.27.5 以上、Node.js 22.12 以上（含 npm），第一次要連網下載相依套件。環境準備腳本會優先沿用已有工具，缺少的工具裝在本專案的 `.tools`，不改系統 PATH。修改程式後，先儲存並關閉該份舊視窗，再請 Codex 建置和開啟。

### Windows x64

學員專案 ZIP 已附執行檔，電腦有 WebView2 即可先開啟。從 GitHub 原始碼開始時，請先建置。以下指令依序用於準備工具、檢查和建置後啟動。

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\Setup.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\Build.ps1 -CheckOnly
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\Start.ps1 -Build
```

### macOS

在 Codex 無法讀取系統版本的 Mac 上，建置腳本會自動用 Go 與 macOS 內建工具封裝同一個應用程式。請先備妥 Apple 命令列工具。系統缺少時可用 `xcode-select --install` 安裝。使用專案腳本準備 Go、Node.js 和 Wails v2，檢查後建置並啟動。

```sh
bash Start.sh --setup
bash Start.sh --check
bash Start.sh --build
bash Start.sh
```

之後只要開啟現有程式，可直接執行 `bash Start.sh`。Mac 版建置在 `build/bin/PocketElfStarter.app`，根目錄有同名捷徑。

## 程式位置

- `frontend/src/App.vue` 管理兩種模式、課表與實作步驟。課程內容在同目錄的 `courseSteps.js`、`lessons.json`、`shared-prompts.json`、`afternoon.json` 和 `supportPrompts.js`。
- 每個功能的 `Panel.vue` 都能直接顯示自訂畫面。原有設定檔 `module.json` 可搭配 `frontend/src/Prototype.vue` 使用共用表單。
- `modules/bank`、`modules/veil`、`modules/todo`、`modules/line` 內的 Panel.vue 是各自的程式入口。可從所在目錄新增元件。
- `materials` 保存虛構教材、開發任務和起始欄位，與學員實際儲存的資料分開。
- `main.go` 啟動視窗及選取資料夾。`folder.go` 讀取支援的設定與欄位。`app.go` 管理本機進度和練習紀錄。
- `AGENTS.md` 提供 Codex 執行時的專案說明與測試方式。
