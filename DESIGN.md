# reccommon 設計 (共通ライブラリ切り出し)

recxxx 系ツール (recmb86 / recgvmvpfz / recpixy / sxvl / rechz2w) で
重複している共通部分を、単独の Go module `reccommon` として切り出す設計。
各ツールは repo と公開状態を今のまま維持し、デバイス固有の差分だけを
手元に残す。

## 実測した重複 (2026-12-28 時点)

| 層 | 現状 |
|---|---|
| `usbdev` (ID / Endpoint / ControlCall / Mock) | recmb86 と recgvmvpfz で**完全同一ファイル**。recpixy は ID を usbfs 内に自前定義 |
| `usbfs` (Linux usbdevfs) | 3 コピー。recmb86 ≈ recgvmvpfz (差分 4–12 行、コメントと import のみ)。recpixy は簡略版 (iso / 割り込み転送なし、BulkWrite は完全書き込み必須)。出自は waya0125/recfriio (MIT) → rechz2w 経由 |
| `winusb` (Windows) | recgvmvpfz のみ所持。usbfs と同じ Device API 形状 (Find / Open / Path / Control / Bulk / Stream) |
| TS 処理 | パケット化・同期探索は recgvmvpfz (stream.Packetizer) と recpixy に、192B 単位切り分けと統計は recmb86 (ts.go) と recpixy に重複。TSStats も同名で別形が 2 つ |
| B-CAS | CardInfo 解析が recgvmvpfz と recpixy に重複。ECM の APDU 組み立てと応答解析は recpixy。T=1 エンジン (ATR 解析・連結・WTX・再送) は recmb86 の apdu.go で、frameIO 抽象の上にある |
| 地上波の小物 | UHF チャンネル→中心周波数 (473143 + (ch-13)*6000 kHz) が各所に直書き |

## 差分として各 repo に残すもの

- デバイスプロトコル本体: boot0 フック (recmb86)、純正ファーム＋Secure
  Auth (recgvmvpfz)、EVA01 コマンド＋バンドル展開 (recpixy)、
  SXVL/JCP (sxvl)
- フロントエンド初期化・選局表、ファームウェアの投入手順
- recpixy の TSDecoder (PIXELA のマーカー復号) と parity 修復の
  機器固有部分、recgvmvpfz の TS 復号 (鍵導出は機種側)
- CLI のサブコマンド構成そのもの (probe / card / record の中身)

## ライブラリの構成 (案)

module `github.com/musemugi1980/reccommon`、MIT、PUBLIC
(PUBLIC の 3 repo が import するので公開が自然。recmb86 は PRIVATE の
まま import できる)。

| パッケージ | 内容 | 正とする現行版 |
|---|---|---|
| `usbdev` | ID、Endpoint、ControlCall、Mock。OS 非依存 | recmb86 / recgvmvpfz の同一ファイル |
| `usbfs` | Linux: Find / Open / Claim / Control / Bulk / Interrupt / Stream / Reset | recgvmvpfz 版 (全部入り)。recpixy の「BulkWrite は完全書き込み必須」は `BulkWriteAll` として併設し、既定の BulkWrite は従来どおり部分書き込みを返す |
| `winusb` | Windows: usbfs と同形の Device | recgvmvpfz 版をそのまま移設 |
| `ts` | Packetizer、同期探索、StripUnits (192B→188B)、CheckTS と TSStats (形を統一)、パリティ修復 | recmb86 + recgvmvpfz の合体。TSStats は recmb86 版を土台に recpixy の項目を追加 |
| `bcas` | CardInfo 解析、ECM APDU 組み立て・応答解析、T=1 エンジン (frameIO 抽象つき) | T=1 は recmb86、語彙は recpixy |
| `isdbt` | UHF チャンネル⇔周波数などの小物 | 新規に集約 |

MULTI2 は recpixy と rechz2w の両方にあるが、出自 (waya0125 の
DES/MULTI2) とライセンス確認が要るので第 2 段で扱う。

## 移行手順 (案)

1. **第 1 段: usbdev + usbfs + winusb + ts**
   - reccommon repo を作り、上記 4 パッケージを移設。各コピー間の差分は
     「全部入り＋オプション」で吸収し、移設元のテストを reccommon 側へ
     持ってくる。ts は TSStats の形の統一も含むので、各 repo の表示側の
     追随もこの段で行う
   - 差し替えは 1 repo ずつ: recmb86 → recgvmvpfz → recpixy の順。
     各 repo で `go test ./...` と実機確認 (VM 101) を通してから次へ
   - 差し替えが済んだ repo から internal のコピーを消す
   - sxvl は usbfs を使わないが ts は使うので、この段から参加する
2. **第 2 段: bcas + isdbt**
   - T=1 エンジンと B-CAS 語彙、チャンネル⇔周波数の集約
3. rechz2w は usbfs の出自元に近く、対象に含めるかは要判断

## バージョンと参照

- 開発中は各 repo の go.mod に `replace` でローカル reccommon を指す
- 区切りごとに reccommon へ v0.x タグを打ち、利用側はタグ参照へ戻す
- reccommon の API は v1 までは変わりうる前提で、各 repo の追随コストが
  小さい範囲 (転送と TS と B-CAS 語彙) に絞る

## ライセンス・出自

- reccommon は MIT。ただし recpixy (GPL-2.0) が MIT ライブラリを使うのは
  問題ない (逆向きの取り込みはしない)
- usbfs の出自 (waya0125/recfriio、MIT) のクレジットとライセンス
  表記は reccommon 側に集約し、各 repo のコピー側の表記は差し替え時に落とす

## 決定事項 (すべて 2026-12-28 ユーザー決定)

- repo 名と module パス: `reccommon` /
  `github.com/musemugi1980/reccommon`
- 第 1 段の範囲: usbdev + usbfs + winusb + ts
- 対象: rechz2w も含める (recmb86 / recgvmvpfz / recpixy / sxvl /
  rechz2w の 5 つ)
- reccommon の公開: PUBLIC、ライセンスは MIT

## 未決定事項

なし。実装は別途 go-ahead を受けてから始める。

## 実装メモ (2026-12-28)

- sxvl は第 1 段の移行対象なし: 調査の結果、sxvl repo は TS の
  パケット化処理を持っていない (discovery / JCP / session のみで、
  record は recgvmvpfz の SXVL バックエンド側)。USB も使わない。
  第 2 段 (bcas / isdbt) でも当面は対象外の見込み。
- 第 1 段は完了 (2026-12-28): recmb86 (30fd38c) / recgvmvpfz
  (a01f8b3) / recpixy (966228c) / rechz2w (b02eb9f) の 4 repo が
  移行し、いずれも実機確認済み (torne / FZ-WH / DT181 / HZ2W)。
  吸収した差分: BulkWriteAll (recpixy の完全書き込み) と
  StartBulkStream (recmb86 のチャネル版ラッパ) を usbfs に併設。
  TSStats は recpixy の同名型が復号器専用の別物だったため、
  reccommon の ts は recmb86 版 (健全性集計) のみ。
  その後 reccommon に v0.1.0 タグを打ち、利用側 4 repo はすべて
  タグ参照へ戻した (recmb86 625b233 / recgvmvpfz 41fb724 /
  recpixy c86ab89 / rechz2w 2581898)。

- 第 2 段も完了 (2026-12-28): bcas (recpixy の APDU 語彙・ECM 探索・
  番組追跡 + recmb86 の T=1 エンジンと ATR 解析) と isdbt
  (UHFChannelFreqKHz) を追加。移行: recpixy (c18690b、DT181 実機)、
  recmb86 (DT295 で APDU 往復 + record 実機)、rechz2w は
  ParseINT のみ採用 (e17b5ef、HZ2W 実機)。recgvmvpfz は不参加
  (FZ はカード処理が機器側リレーで、INT 応答の並びがホスト側
  APDU と異なるため)。XZ の選局式は範囲が 13–62 と異なるので
  isdbt (13–52) へ寄せず従来のまま。
