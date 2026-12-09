# Tasks: 003-shopping-cart

- [x] T1 資料：`orders`／`order_items` 遷移＋`models/order.go`（建單 Transaction＋編號＋狀態機）＋Dish 含 `price`／`available`
- [x] T2 菜單＋購物車：`/menu`＋Header 數量＋`/cart`（改量／刪／小計，session JSON 存）＋公開 cart API 5 支
- [x] T3 結帳：`/checkout`（分店／姓名／電話／取餐時間＋備餐 20min 驗證）→原子建單→`/order/success`（清空購物車）＋`POST /api/orders` 限流 30/min
- [x] T4 查詢：`/order/lookup`（編號＋電話）＋`GET /api/orders/lookup`
- [x] T5 後台訂單：側欄第 12 模組＋列表過濾＋明細＋改狀態（終態鎖）＋管理 API 3 支
- [x] T6 測試：全鏈加購結帳查單改狀態／下架阻擋／401／限流＋`go build`＋開站驗收
