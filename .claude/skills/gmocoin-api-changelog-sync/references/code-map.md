# ドキュメントのアンカー ↔ gogmocoin のコード対応表

変更履歴の各項目に付いているアンカー(`[#assets]` など)から、手を入れる場所を引くための表。
この表は作成時点(2026-12)のスナップショット。ファイルの有無は必ず `ls` / `grep` で確かめ、
エンドポイントを追加したらこの表も更新すること(次回以降の自分が楽になる)。

## 目次
- REST(Public / Private)
- WebSocket(Public / Private)
- 横断的なもの(銘柄・列挙値・エラーコード・制限)
- 実装パターン
- README

## REST

パスはドキュメント上 `/public/v1/...` / `/private/v1/...` だが、コードでは `"/v1/..."` を渡す
(ホストのプレフィックスは `RestAPIBase` が付ける)。

| アンカー | パス | 実装ファイル (api/…) | 備考 |
|---|---|---|---|
| status | GET /public/v1/status | public/rest/status.go, model/status.go | |
| ticker | GET /public/v1/ticker | public/rest/ticker.go | |
| orderbooks | GET /public/v1/orderbooks | public/rest/orderbooks.go | |
| trades | GET /public/v1/trades | public/rest/trades.go | |
| klines | GET /public/v1/klines | public/rest/klines.go | |
| symbols | GET /public/v1/symbols | public/rest/symbols.go | |
| margin | GET /private/v1/account/margin | private/rest/account_margin.go | |
| assets | GET /private/v1/account/assets | private/rest/account_assets.go | |
| exchangeFeeHistory | GET /private/v1/account/exchangeFee/history | private/rest/exchange_fee_history.go, model/exchange_fee_history.go | |
| withdrawalAddresses | GET /private/v1/account/withdrawal/crypto/addresses | private/rest/withdrawal_addresses.go, model/withdrawal_addresses.go | |
| withdrawalPurposes | GET /private/v1/account/withdrawal/crypto/purposes | private/rest/withdrawal_purposes.go, model/withdrawal_purposes.go | |
| withdrawalNations | GET /private/v1/account/withdrawal/crypto/nations | private/rest/withdrawal_nations.go, model/withdrawal_nations.go | |
| withdrawalProvinces | GET /private/v1/account/withdrawal/crypto/provinces | private/rest/withdrawal_provinces.go, model/withdrawal_provinces.go | |
| withdrawal | POST /private/v1/account/withdrawal/crypto | private/rest/withdrawal.go, model/withdrawal.go | 入力検証は validateWithdrawalReq |
| withdrawalStatus | GET /private/v1/account/withdrawal/crypto/status | private/rest/withdrawal_status.go, model/withdrawal_status.go | |
| cancelWithdrawal | POST /private/v1/account/withdrawal/crypto/cancel | private/rest/cancel_withdrawal.go, model/cancel_withdrawal.go | |
| tradingVolume | GET /private/v1/account/tradingVolume | (model だけ存在: private/rest/model/account_trading_volume.go) | 未実装 |
| orders | GET /private/v1/orders | private/rest/orders.go | |
| active-orders | GET /private/v1/activeOrders | private/rest/active_orders.go | |
| executions | GET /private/v1/executions | private/rest/executions.go | |
| latest-executions | GET /private/v1/latestExecutions | private/rest/last_executions.go | ファイル名が last_ |
| open-positions | GET /private/v1/openPositions | private/rest/open_position.go | |
| position-summary | GET /private/v1/positionSummary | private/rest/position_summary.go | |
| order | POST /private/v1/order | private/rest/order.go | |
| change-order | POST /private/v1/changeOrder | private/rest/change_order.go | |
| cancel-order | POST /private/v1/cancelOrder | private/rest/cancel_order.go | |
| close-order | POST /private/v1/closeOrder | private/rest/close_order.go | |
| close-bulk-order | POST /private/v1/closeBulkOrder | private/rest/close_bulk_order.go | |
| change-losscut-price | POST /private/v1/changeLosscutPrice | private/rest/change_losscut_price.go | |
| ws-auth-post / -put / -delete | /private/v1/ws-auth | private/rest/ws_auth.go | |

作成時点で未実装のもの(変更履歴に出てきたら「新規エンドポイント」として扱う):
fiatDepositHistory, fiatWithdrawalHistory, depositHistory, withdrawalHistory, transfer, cancel-orders, cancel-bulk-order, tradingVolume。
ただし「変更履歴に載っている変更を取り込む」のがこのスキルの範囲なので、
変更履歴の対象期間に出てこない未実装エンドポイントを勝手に実装しないこと。

## WebSocket

| アンカー | チャンネル | 実装ファイル (api/…) |
|---|---|---|
| ws-ticker | ticker | public/ws/ticker.go, public/ws/model/ticker.go |
| ws-orderbooks | orderbooks | public/ws/orderbooks.go |
| ws-trades | trades | public/ws/trades.go |
| ws-execution-events | executionEvents | private/ws/execution_events.go, private/ws/model/execution_events.go |
| ws-order-events | orderEvents | private/ws/order_events.go, private/ws/model/order_events.go |
| ws-position-events | positionEvents | private/ws/position_events.go |
| ws-position-summary-events | positionSummaryEvents | private/ws/position_summary_events.go |

チャンネル名の定数は `common/consts/websocket_channel.go`。

## 横断的なもの

| 変更の種類 | 場所 | 注意 |
|---|---|---|
| 銘柄の追加 (`parameters-ref`, 「〜を追加しました」で symbol に値が増える) | common/consts/symbol.go の const と `allSymbols` の両方 | `Symbol.UnmarshalJSON` は `allSymbols` に無い値で `ErrUnsupportedSymbol` を返す。追加漏れはレスポンスのパース失敗に直結する |
| 銘柄の削除 | 同上 | 定数は消さず `// Deprecated:` を付ける(下記)。`allSymbols` からも消さない(過去の注文履歴などで返ってくる可能性があるため) |
| 列挙値の追加 (cancelType, status, settleType …) | common/consts/*.go | 独自の UnmarshalJSON で検証している型(Symbol, TierLevel など)は検証用スライスにも追加 |
| エラーコード (`error-code`) | なし | ライブラリはエラーコード定数を持たず `APIError.Messages` にそのまま入る。通常はコード変更不要 |
| 制限・APIキー・認証の説明 (`restrictions`, `api-key`) | なし(内容次第) | レート制限値などをコードに持っていない限りドキュメントのみの変更 |
| 説明文の明確化のみ | なし | コード変更不要。ただし godoc の説明が古くなっていれば直す |

### 削除系の扱い(このリポジトリの方針)
エクスポート済みの識別子を消すと破壊的変更になり、svu がメジャーバージョンを上げてしまう。
そのため削除は次のように扱う:

```go
// SymbolDAI is the spot trading symbol for Dai.
//
// Deprecated: GMO Coin stopped handling DAI on 2026-06-06 (API changelog).
SymbolDAI = Symbol("DAI")
```

- 定数・フィールド・メソッドは残し、`Deprecated:` 段落を付ける(godoc と staticcheck が認識する形式: 空コメント行のあとに `Deprecated: `)
- バリデーション用スライスからも消さない
- コミットは `feat!` / `BREAKING CHANGE` にしない

## 実装パターン

既存ファイルを1つ開いて同じ形にそろえるのが一番確実。要点だけ:

- **REST エンドポイント1つ = 1ファイル + model 1ファイル**。
  `XxxInterface`(`Xxx()` と `XxxWithContext(ctx, …)` の組)、`newXxx(apiKey, secretKey)`、
  `api.RestAPIBase` を埋め込んだ非公開 struct。`private/rest/client.go` の `Client` interface、
  `client` struct、`NewWithKeys` の3か所に追加する。Public も同様に `public/rest/client.go`。
- GET は `url.Values` を `a.Get(ctx, params, "/v1/...")`、POST/PUT/DELETE は Req struct を渡す。
- レスポンスは `model.ResponseCommon` を埋め込み、`Success()` が false なら `Error()` を返す。
  unmarshal 失敗時は `fmt.Errorf("[Xxx]error:%v,body:%s", err, res)`。
- 型: 価格・数量は `decimal.Decimal`(文字列で返る値も decimal で受ける)、
  銘柄は `consts.Symbol`、時刻は `time.Time`、ID で文字列として返るものは `int64` + `json:",string"`。
  ドキュメントで「null の場合がある」とされる値はポインタにする。
- 任意パラメータを POST で送るときは `omitempty` + ポインタ(`*decimal.Decimal`, `*string`)。
- **既存メソッドに引数を足すのは破壊的変更**になる。任意パラメータ(例: `clientOrderId`)が増えたときは、
  既存シグネチャはそのままにして、オプション struct を受ける新メソッド
  (例: `OrderWithOptions(ctx, req model.OrderReq)` のような形)を足すか、既存のオプション引数の仕組みがあればそれに乗る。
  どちらにするかはリポジトリ内に前例があるかを `grep` して合わせる。前例がなければ計画の段階でユーザーに案を示す。
- レスポンスへのフィールド追加は struct にフィールドを足すだけで後方互換。
- **`consts` の型を名前なしで埋め込まない**。`consts.Symbol \`json:"symbol"\`` のように匿名で埋め込むと、
  `(*Symbol).UnmarshalJSON` が外側の struct に昇格し、要素オブジェクトを丸ごと銘柄として読もうとして
  パースに失敗する（以前、資産残高・注文・約定などのレスポンスがすべてこの状態だった）。
  必ず `Symbol consts.Symbol \`json:"symbol"\`` と名前付きにする。
- テスト: 新しいレスポンス model は、ドキュメントの Response example(`section` サブコマンドの ```json)を
  `model/<name>_test_success.json` として置き、unmarshal テストを書く(`account_trading_volume_test.go` が手本)。
  新しい銘柄や列挙値は、その値を含む JSON が unmarshal できることをテストする。

## README

`README.md` と `README.ja.md` の "Implemented API list" にエンドポイント/チャンネルを足す。
両方の書式を合わせること。
