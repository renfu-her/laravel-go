# Feature Specification: 前臺呼呼鍋物官網首頁

**Feature Branch**: `001-hotpot-frontend`

**Created**: 2026-12-09

**Status**: Draft

**Input**: 前臺長截圖（呼呼鍋物：Header、Hero、5 特色、人氣鍋物 x4、最新消息 x4、品牌故事、全台分店 x7、顧客好評、Footer）。本規格只收斂「前臺首頁呈現」，購物車、上傳圖片、後台 API／管理介面另開規格。

## User Scenarios & Testing

### User Story 1 - 訪客一眼看懂品牌與招牌鍋物 (Priority: P1)

訪客從手機或桌機開啟首頁，看到 Header 導覽、呼呼鍋物 Hero（含標語「鮮熬湯底 · 嚴選食材 · 聚餐首選」）、5 項特色（海陸講究、嚴選食材、新鮮蔬菜、自助吧暢享、聚餐首選）與人氣鍋物推薦（含「查看完整菜單」入口）。

**Why this priority**: 首屏決定訪客是否繼續看；鍋物推薦是導流到菜單／點餐的核心。

**Independent Test**: 只做這一包也能上線當 MVP：開啟 `/`，Header、Hero、特色 x5、人氣鍋物 x4 與菜單連結全部可見可點。

**Acceptance Scenarios**:

1. **Given** 首頁已上線，**When** 訪客開啟 `/`，**Then** Header 顯示 logo「呼呼鍋物」＋6 導覽（關於我們、最新消息、菜單介紹、全台分店、夥伴招募、聯絡我們）＋綠色「加入 LINE 好友」按鈕。
2. **Given** 首頁 Hero，**When** 訪客閱讀主視覺，**Then** 看到標題「呼呼鍋物」、標語與鍋物主圖。
3. **Given** 人氣鍋物區，**When** 訪客瀏覽，**Then** 看到 4 道鍋（紅蝦干貝海陸鍋、剝皮辣椒鍋、海龍王總匯鍋、起司牛奶鍋，附圖＋一句描述）與「查看完整菜單 →」連結。
4. **Given** 窄螢幕（375px），**When** 訪客瀏覽，**Then** Header 收合（漢堡選單）、各區塊單欄堆疊、無橫向捲軸。

---

### User Story 2 - 訪客追最新消息與活動 (Priority: P2)

訪客在「最新消息與活動」看到 4 張活動卡（圖＋日期＋標題＋摘要），點「更多優惠」看全部。

**Why this priority**: 活動是回訪動機，僅次於首屏轉換。

**Independent Test**: 4 張卡片資料正確渲染，點卡片進內頁（或佔位頁），點「更多優惠 →」進列表頁。

**Acceptance Scenarios**:

1. **Given** 消息區有 4 筆資料，**When** 訪客瀏覽，**Then** 每張卡顯示活動圖、日期（如 2026.12.02）、標題、2 行摘要。
2. **Given** 訪客點擊任一卡片，**When** 跳轉，**Then** 進入該活動內頁（首版可用佔位內頁＋正確標題）。
3. **Given** 訪客點擊「更多優惠 →」，**When** 跳轉，**Then** 進入消息列表頁（首版可用佔位頁）。

---

### User Story 3 - 訪客找離他最近的分店 (Priority: P3)

訪客在「全台分店資訊」看到 7 間店（林口仁愛店、汐止店、蘆洲中山店、蘆洲長榮店、南崁店、淡大店、土城店），每間有照片、地址、電話、地圖／FB 連結。

**Why this priority**: 分店資訊直接帶動到店；優先順序排在轉換與回訪之後。

**Independent Test**: 7 間店全部渲染，地址電話正確，點地圖圖示開新分頁到 Google Maps，點 FB 圖示到粉專。

**Acceptance Scenarios**:

1. **Given** 分店資料 7 筆，**When** 訪客瀏覽分店區，**Then** 每間店顯示照片、店名、地址、電話（`tel:` 連結）。
2. **Given** 訪客點擊地圖圖示，**When** 開啟，**Then** 新分頁開啟該店 Google Maps 連結。
3. **Given** 分店缺照片，**When** 渲染，**Then** 顯示佔位圖而非破圖。

---

### User Story 4 - 訪客建立信任（品牌故事＋好評） (Priority: P3)

訪客看到「關於呼呼鍋物的初心」品牌故事（文字＋店內實景圖）與「顧客的好評與感動」輪播（至少看到歐拉、Angel、阿強三則＋星等＋分頁點）。

**Why this priority**: 信任加分，但不阻擋點餐與到店主線。

**Independent Test**: 故事文字圖齊備；好評輪播可左右切換、分頁點可跳頁。

**Acceptance Scenarios**:

1. **Given** 品牌故事區，**When** 訪客閱讀，**Then** 看到標題、兩段初心文字與餐廳實景圖。
2. **Given** 好評輪播，**When** 訪客點左右箭頭或分頁點，**Then** 卡片切換且星等與名字正確。

### Edge Cases

- 圖片缺失或載入失敗：顯示佔位圖，版面不塌陷。
- 消息／分店 API 無資料：該區顯示「敬請期待」空狀態而非空白。
- 店名過長、摘要過長：截斷＋省略號，卡片等高。
- LINE 按鈕連結未設定：[NEEDS CLARIFICATION: LINE 好友連結由誰提供？] 首版先用 `#` 佔位並在頁尾註明。
- 無障礙：所有圖片有 `alt`；輪播可用鍵盤左右鍵操作。

## Requirements

### Functional Requirements

- **FR-001**: 首頁 MUST 依序渲染 Header／Hero／5 特色／人氣鍋物／最新消息／品牌故事／全台分店／顧客好評／Footer。
- **FR-002**: Header MUST 含 6 個錨點導覽（關於我們→#story、最新消息→#news、菜單介紹→#menu、全台分店→#stores、夥伴招募、聯絡我們）＋「加入 LINE 好友」外連按鈕。
- **FR-003**: Hero MUST 含主標「呼呼鍋物」、標語、主視覺圖，桌機左右排、手機上下排。
- **FR-004**: 特色列 MUST 為 5 項（海陸講究、嚴選食材、新鮮蔬菜、自助吧暢享、聚餐首選），每項含圖示＋標題＋一句說明。
- **FR-005**: 人氣鍋物區 MUST 渲染 4 道鍋（名稱＋圖＋一句描述）與「查看完整菜單 →」連結。
- **FR-006**: 最新消息區 MUST 渲染 4 張卡（圖＋日期＋標題＋摘要）與「更多優惠 →」連結；卡片可點進內頁。
- **FR-007**: 品牌故事區 MUST 含「關於呼呼鍋物的初心」＋兩段文字＋店內實景圖。
- **FR-008**: 分店區 MUST 渲染 7 間店（店名＋照片＋地址＋電話 `tel:` 連結＋地圖／FB 外連圖示）。
- **FR-009**: 好評區 MUST 為輪播，含星等、評論、名字，支援左右箭頭＋分頁點＋鍵盤操作。
- **FR-010**: Footer MUST 含 logo 與「© 2026 呼呼鍋物 [NEEDS CLARIFICATION: 公司全名？] All Rights Reserved.」。
- **FR-011**: 首頁 MUST 為 RWD：≥1024px 多欄、375px 單欄無橫向捲軸；圖片延遲載入（`loading="lazy"`，Hero 除外）。
- **FR-012**: 首頁資料 MUST 先以靜態內容實作，資料結構（Dish、News、Store、Testimonial）需與後續後台 API 欄位對齊（見 Key Entities）。
- **FR-013**: 實作位置 MUST 在 Laravel Go 前台（`routes/web.go`＋前台 view／Inertia 頁二選一，[NEEDS CLARIFICATION: 本專案前台要用 Blade 式 views 還是 Inertia React？預設 views]）。

### Key Entities

- **Dish（鍋物）**: 名稱、主圖、短描述、標籤（如人氣）、排序。
- **News（消息）**: 標題、日期、封面圖、摘要、內文（首版內文可佔位）。
- **Store（分店）**: 店名、照片、地址、電話、地圖連結、FB 連結、排序。
- **Testimonial（好評）**: 名字、星等（1–5）、評論、頭像（可缺）。
- **NavItem（導覽）**: 標籤、錨點／連結、是否外連。

## Success Criteria

### Measurable Outcomes

- **SC-001**: 訪客開啟 `/` 後 3 秒內看到完整 Hero 與 Header（本機量測，圖片快取前）。
- **SC-002**: 4 道人氣鍋、4 則消息、7 間分店、5 項特色數量與截圖一致（逐項核對零缺漏）。
- **SC-003**: 375px 與 1440px 下無橫向捲軸，各區不重疊（Chrome DevTools 裝置列驗收）。
- **SC-004**: 所有外連（LINE、Maps、FB、查看完整菜單、更多優惠）點擊後目標正確（10 個連結逐一驗收）。

## Assumptions

- 首版內容寫死在前台，後台 CMS／API 是下一份規格，不在本 scope。
- 圖片先用截圖同款佔位圖或由業主提供；未提供前用純色佔位＋正確 `alt`。
- 語系只有繁中；夥伴招募、聯絡我們首版可為錨點或佔位頁。
- 實作棧為 Laravel Go（Go 1.27＋）；前台渲染方式待確認（預設 server-rendered views）。
- 本規格不含購物車與圖片上傳（另開 `002-cart`、`003-upload` 規格）。
