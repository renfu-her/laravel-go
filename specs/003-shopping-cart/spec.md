# Feature Specification: 購物車與訂單（前台＋後台 API＋管理介面）

**Feature Branch**: `003-shopping-cart`

**Created**: 2026-12-09

**Status**: Draft

**Input**: 無截圖。依火鍋店（呷呼霸佰元鍋物）情境＋先前結論收斂：前台購物車 view、後台訂單 API、管理介面訂單 view 三層一次做。圖片上傳見 `002-admin-backend`，前台首頁見 `001-hotpot-frontend`。

## User Scenarios & Testing

### User Story 1 - 訪客把鍋物放進購物車 (Priority: P1)

訪客在菜單（人氣鍋物／菜單介紹）按「加入」把鍋物放進購物車，Header 購物車圖示即時顯示數量；開購物車抽屜／頁面可改數量、刪品項、看小計。

**Why this priority**: 沒加購就沒有訂單；購物車是整條線的入口。

**Independent Test**: 不結帳也能驗收：加 3 道鍋→改數量→刪 1 道→重整頁面購物車還在。

**Acceptance Scenarios**:

1. **Given** 菜單頁有可點餐品，**When** 訪客按某道鍋「加入」，**Then** Header 購物車數量＋1 並有加入回饋（toast／抽屜彈出）。
2. **Given** 購物車有 2 道鍋各 1 份，**When** 把其中一道改為 3 份，**Then** 該列小計與總計即時重算。
3. **Given** 購物車有品項，**When** 訪客重整或關掉重開（同瀏覽器），**Then** 購物車內容保留。[NEEDS CLARIFICATION: 免登入 session 購物車是否足夠？預設是，登入會員為後續版。]
4. **Given** 某品項已下架或改價，**When** 訪客開啟購物車，**Then** 該列標示「已下架／價格已更新」並以結帳當下後端價格為準。

---

### User Story 2 - 訪客結帳送出訂單 (Priority: P1)

訪客在購物車頁按結帳，填取餐分店、姓名、電話、取餐時間、備註，確認金額後送出，看到訂單成功頁（含訂單編號與取餐資訊）。

**Why this priority**: 轉換終點；與加購同為 MVP 必備。

**Independent Test**: 購物車有 1 道鍋→填表→送出→成功頁顯示編號；電話格式錯被擋下。

**Acceptance Scenarios**:

1. **Given** 購物車非空，**When** 送出完整有效結帳表單，**Then** 建立訂單並進成功頁，顯示訂單編號、品項、金額、取餐分店與時間。
2. **Given** 姓名／電話／分店／取餐時間任一缺或電話格式錯，**When** 送出，**Then** 擋下並標紅該欄，不建單。
3. **Given** 送出瞬間某品項剛下架，**When** 後端驗證，**Then** 回錯誤並請訪客回購物車確認，不建半單。
4. **Given** 訂單成功，**When** 訪客看成功頁，**Then** 購物車已清空；重整成功頁不重複建單。
5. **Given** 首版，**When** 結帳，**Then** 無線上付款，到店／到取餐時付款。[NEEDS CLARIFICATION: 首版是否完全不做線上金流？預設不做。]

---

### User Story 3 - 管理員處理訂單 (Priority: P2)

管理員在後台「訂單管理」看到訂單列表（編號、時間、分店、品項摘要、金額、狀態），可搜尋／按分店與狀態過濾，開明細並切換狀態（新訂單→備餐中→待取餐→完成／取消）。

**Why this priority**: 餐廳接單作業核心；依賴前台先有單，故排 P2。

**Independent Test**: 建 3 張測試單→過濾→改狀態→前台成功頁（或查詢頁）狀態同步。

**Acceptance Scenarios**:

1. **Given** 有多筆訂單，**When** 開啟訂單列表，**Then** 倒序顯示，每列有編號、時間、分店、金額、狀態徽章。
2. **Given** 列表頁，**When** 用關鍵字／分店／狀態過濾，**Then** 只剩命中訂單。
3. **Given** 開啟訂單明細，**When** 切換狀態，**Then** 狀態持久化且只能走合法轉換（完成／取消後不可再改）。
4. **Given** 訪客視角，**When** 用訂單編號＋電話查詢，**Then** 看到該單狀態與取餐資訊（看不到別人訂單）。[NEEDS CLARIFICATION: 要不要訂單查詢頁？預設要，成功頁附連結。]

### Edge Cases

- 結帳與改價併發：以後端結帳當下價格為準，前端總計僅參考。
- 取餐時間早於現在＋備餐時間：擋下並提示最早可取時間。[NEEDS CLARIFICATION: 備餐時間預設 20 分鐘？預設是。]
- 惡意大量建單：結帳 API 限流＋驗證碼或簡訊擇一。[NEEDS CLARIFICATION: 首版只做限流？預設限流＋同 session 冷卻。]
- 購物車放著 7 天：過期清空並提示。[NEEDS CLARIFICATION: 購物車有效期？預設 7 天。]

## Requirements

### Functional Requirements

- **FR-001**: 前台 MUST 有菜單加購入口（人氣鍋物卡＋菜單頁）、Header 購物車數量、購物車抽屜或頁面、結帳頁、成功頁、訂單查詢頁。
- **FR-002**: 購物車 MUST 免登入可用（session／signed cookie），支援增／改量／刪／清空，數量上限每品項 20。[NEEDS CLARIFICATION: 上限？預設 20。]
- **FR-003**: 購物車 MUST 在品項下架或改價時標示並以結帳當下後端資料為準。
- **FR-004**: 結帳表單 MUST 含取餐分店（下拉，取自分店資料）、姓名、電話（台灣手機／市話格式）、取餐時間（不可早於 now＋備餐時間）、備註（選填）。
- **FR-005**: 建單 MUST 原子化（訂單＋品項一次寫入，任一失效整單 rollback），訂單編號 MUST 唯一可讀（如日期＋流水）。
- **FR-006**: 訂單狀態機 MUST 為 新訂單→備餐中→待取餐→完成，任一非終態可取消；完成／取消為終態不可再轉。
- **FR-007**: 後台 MUST 新增「訂單管理」模組（側欄入口＋列表＋明細＋狀態切換＋搜尋過濾），同 `002` 後台版面與登入保護。[NEEDS CLARIFICATION: 側欄要加第 12 個模組？預設加。]
- **FR-008**: 公開 API（購物車讀寫、建單、訂單查詢）MUST 免登入但限流；管理 API（列表、明細、改狀態）MUST 登入＋`002` 同套 session。
- **FR-009**: 菜單品項資料 MUST 含價格、可點狀態，分店；首版可用種子資料，菜單 CMS 為後續規格（`002` 菜單介紹佔位頁之後補）。[NEEDS CLARIFICATION: 價格誰定、是否各店同價？預設各店同價。]
- **FR-010**: 實作位置 MUST 在 Laravel Go：前台 view（`routes/web.go`）、管理 view（同）、API（`routes/api.go`＋handlers＋models），渲染棧與 `001`／`002` 決議同棧。

### Key Entities

- **Dish（可點品項）**: 名稱、圖、價格、所屬分類（鍋物／加購／飲料）、可點狀態、排序。各店同價（預設）。
- **Cart（購物車）**: session 綁定、CartItem 列表（dish＋數量＋加入當下單價快照）、小計、有效期。
- **Order（訂單）**: 訂單編號*、分店、姓名、電話、取餐時間、備註、金額總計、狀態、建立／更新時間。
- **OrderItem（訂單品項）**: 所屬訂單、品名快照、單價快照、數量、小計。
- **OrderStatus（狀態）**: 新訂單、備餐中、待取餐、完成、取消＋轉換規則。

### API 草案（plan 階段定稿）

- `GET /api/menu` 菜單（含價格與可點狀態）
- `GET /api/cart`、`POST /api/cart/items`、`PATCH /api/cart/items/{id}`、`DELETE /api/cart/items/{id}`、`DELETE /api/cart`
- `POST /api/orders`（建單）、`GET /api/orders/lookup?no=&phone=`（查詢）
- `GET /api/admin/orders`、`GET /api/admin/orders/{id}`、`PATCH /api/admin/orders/{id}/status`（需登入）

## Success Criteria

### Measurable Outcomes

- **SC-001**: 加購→改量→刪除→重整保留→結帳→成功頁全程可用，任一步驟失敗不建半單。
- **SC-002**: 三種阻擋（空欄／電話錯／取餐時間過早）各自被擋且訊息明確。
- **SC-003**: 後台改狀態後，訂單查詢頁狀態一致；終態訂單不可再轉（逐條轉換驗收）。
- **SC-004**: 未登入打管理訂單 API 回 401；結帳 API 連打 30 次被限流擋下。

## Assumptions

- 免登入購物車＋到店付款；會員、金流、發票、外送為後續版。
- 備餐時間 20 分鐘、購物車有效 7 天、每品項上限 20、分店同價（皆為預設，待確認）。
- 菜單內容首版種子資料，CMS 後續補；前台菜單頁版面沿用 `001` 人氣鍋物卡片風格。
- 渲染與 session 機制與 `001`／`002` 決議同棧；`laravel new` 骨架待建。
