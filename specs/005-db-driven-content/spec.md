# Feature Specification: 內容 DB 化與 .env 分工

**Feature Branch**: `005-db-driven-content`

**Created**: 2026-12-16

**Status**: Draft

**Input**: User description:「現在所有的東西可以使用 DB 取代嗎，是 .env 可以使用嗎」

## 評估結論（先講）

- **內容可以進 DB，而且大半已在 DB**：菜單（dishes）、最新消息（news）、分店（stores）、評價（testimonials）、訂單（orders）、帳號（users）都有資料表，首頁與菜單頁都是查 DB 顯示。還寫死在程式裡的只有：5 項特色（`handlers/home/show.go`）、品牌名與頁面標題、Hero 文案、品牌主張句、品牌故事、收尾區塊、頁尾文案、LINE 連結、價格下限「NT$149 起」、首頁四張照片路徑。
- **不是「所有東西」都進 DB**：路由、CSS、JS、模板結構是程式，不進 DB。圖片檔案本身不進 DB，DB 只存路徑（現行 dishes.image、news.image、stores.photo 就是這樣）。
- **`.env` 技術上能讀自訂鍵，但不適合放內容**：Laravel Go 載入 `.env` 時會把每個鍵值都匯出到環境變數（`config.Env.Export`），程式可用 `os.Getenv` 讀自訂鍵，現行程式也用這個方式讀 `CAPTCHA_TEST_CODE`。但 `.env` 只有平面字串：多筆資料要自己解析、改了要重啟服務、沒有後台編輯介面，而且會把密鑰和公開文案混在一起。所以 `.env` 只留部署設定（`APP_KEY`、`DATABASE_URL`、`SERVER_PORT`、`APP_URL` 等），內容一律進 DB。

## User Scenarios & Testing

### User Story 1 - 特色與網站文字由 DB 驅動 (Priority: P1)

訪客開啟首頁，看到的 5 項特色、品牌名、標題文案、品牌故事、頁尾文案全部來自 DB。管理者改 DB（之後由後台）後，不改任何程式、不用重啟服務，頁面就跟著變。

**Why this priority**: 這是問題的核心——目前改一個字要改模板或 handler 重新部署；進 DB 後文案與資料同一個來源。

**Independent Test**: 只改 DB 裡一項特色的標題或品牌名設定，重新整理首頁，該字即更新；程式碼沒有改。

**Acceptance Scenarios**:

1. **Given** seed 已跑，**When** 開啟 `/`，**Then** 5 項特色由 DB features 表顯示，畫面與現在相同。
2. **Given** 管理者把設定 `brand_name` 改成其他名稱，**When** 開啟任一前台頁，**Then** Header、頁尾、頁面標題同步顯示新名稱。
3. **Given** 某設定鍵缺值，**When** 開啟頁面，**Then** 用程式內建預設文案兜底，不出現空白。
4. **Given** DB 還沒有任何特色/設定列，**When** 跑 seeder，**Then** 種子寫入目前畫面上的文字（只在表為空時寫，跟現行 seeders 一致）。

---

### User Story 2 - `.env` 只管部署設定 (Priority: P1)

維運人員沿用現行方式：`.env` 放 `APP_KEY`、`APP_URL`、`SERVER_PORT`、`DATABASE_URL`、session/cache/queue 設定。內容型鍵值不放 `.env`，避免維護兩套來源。

**Why this priority**: 先把分工定死，後面實作才不會把新文案又寫進 `.env`。

**Independent Test**: 搜尋程式碼，內容字串（品牌名、特色標題、NT$149）只出現在 seeders 與設定預設值，不出現在 `.env*` 範本以外的設定來源。

**Acceptance Scenarios**:

1. **Given** 正式機 `.env`，**When** 只改 `SERVER_PORT` 與 `APP_URL`，**Then** 服務在新 port 與新網域啟動，內容不受影響。
2. **Given** 開發者要新增顯示用文字，**When** 查本規格，**Then** 明確知道該進 DB 設定而不是 `.env`。

---

### User Story 3 - 後台可維護全部內容 (Priority: P2)

管理員在後台 CRUD 菜單、分店、評價、特色與網站設定，不需要直接改 DB 或改 seeders。消息（news）已有後台，維持不變。

**Why this priority**: 進了 DB 若沒有後台介面，維護者一樣要找工程師；但此項依賴 US1 的資料表先定位，可後做。

**Independent Test**: 登入後台，新增一間分店與一道菜，編輯品牌名設定，前台 `/` 與 `/menu` 立刻反映。

**Acceptance Scenarios**:

1. **Given** 已登入，**When** 在後台新增分店，**Then** 首頁分店列表出現新分店。
2. **Given** 已登入，**When** 在後台停用某道菜，**Then** 菜單頁不再顯示它。
3. **Given** 未登入，**When** 開後台內容頁，**Then** 被導回 `/backend/login`。

### Edge Cases

- 設定鍵缺值：用預設文案兜底，不顯示空白、不出錯（FR-005）。
- features 表為空：首頁特色區不顯示假資料，seeder 跑過後才有內容。
- 圖片：DB 只存路徑字串，檔案留在 `app/public/img` 或上傳目錄；路徑壞掉時沿用現行容忍行為（破圖由瀏覽器處理，不另做檢查）。
- 改品牌名：`APP_NAME` 與設定 `brand_name` 預設一致；前台顯示以 DB 設定為準，Inertia share 的 `name` 不在此範圍。
- 既有 DB：只新增資料表與 seeder，不改既有表結構、不搬既有資料列。

## Requirements

### Functional Requirements

- **FR-001**: 特色 MUST 進 DB：新增 `features` 表（icon、title、desc、sort、enabled），首頁改查 DB，移除 `show.go` 寫死的 5 項陣列。
- **FR-002**: 網站文字 MUST 進 DB 設定：新增 `site_settings` 鍵值表（key 唯一、value 文字），涵蓋品牌名、品牌小字、Hero 標題與說明、主張句、故事三段、收尾標題與說明、價格下限文字、LINE 連結、頁尾版權行；載入來源依 plan 決定注入方式（模板函式或 PageData 欄位），各前台頁與後台登入/側欄品牌一致讀同一份設定。
- **FR-003**: 菜單首頁照片路徑 SHOULD 進設定：Hero、offer 兩圖、故事圖、收尾圖的路徑與 alt 進 `site_settings`（或內容表欄位），模板不再寫死 `/img/photo-*.webp`。
- **FR-004**: `.env` MUST 只放部署與密鑰設定：`APP_KEY`、`APP_URL`、`APP_ENV`、`APP_DEBUG`、`SERVER_HOST/PORT`、`DATABASE_URL`、session/cache/queue 等。內容字串不得新增為自訂 `.env` 鍵；既有 `CAPTCHA_TEST_CODE`（測試用）維持例外。
- **FR-005**: 設定缺鍵或 features 為空時 MUST 有兜底：設定用模型層預設值（單一處定義，同目前文案），不顯示空白。
- **FR-006**: Seeder MUST 只在對應表為空時寫入種子（沿用現行 `tableEmpty` 模式），種子文字取自目前畫面文案，保證遷移前後畫面一致。
- **FR-007**: 後台 MUST 提供 dishes、stores、testimonials、features、site_settings 的 CRUD（沿用 news 的 handler 與表單模式，含登入保護）；news、uploads、orders 行為不變。
- **FR-008**: 不在範圍內 MUST 不動：路由路徑、CSS/JS、模板結構、既有資料表結構、訂單流程、SQLite 引擎。

### Key Entities

- **Feature**：icon、title、desc、sort、enabled（首頁 5 特色）。
- **SiteSetting**：key、value（單一鍵值一列）——品牌與各頁文案的單一來源。
- **既有不變**：Dish、News、Store、Testimonial、Order、User（僅補後台 CRUD，不改結構）。

## Success Criteria

### Measurable Outcomes

- **SC-001**: 改 DB 任一特色標題或 `brand_name` 設定後，重新整理 `/` 立即反映，不需改程式、不需重啟。
- **SC-002**: 全倉搜尋特色標題（鮮熬湯底等）只出現在 seeders、設定預設值與測試，不再出現在 `handlers/home`。
- **SC-003**: 後台可新增/編輯/停用菜單、分店、評價、特色與網站設定，未登入一律導回登入頁。
- **SC-004**: `go test ./...` 全綠；新增測試覆蓋「改 DB 設定後畫面跟著變」與「設定缺鍵時兜底」。
- **SC-005**: `.env*` 範本中沒有任何內容型鍵值（品牌名、文案、價格）。

## Assumptions

- 「所有的東西」解讀為：使用者的可見內容（文字、清單資料、圖片路徑）。程式結構與樣式不在此範圍。
- 資料庫維持 SQLite（`DATABASE_URL=sqlite:...`），不換引擎。
- 設定採鍵值表（key-value）而非單列超寬表，方便逐項在後台編輯。
- 本規格先行，實作依 plan.md 的 phase 順序另行執行；未經確認不直接動程式。
