# reccommon

recxxx 系ツール (recmb86 / recgvmvpfz / recpixy / sxvl / rechz2w) で
共有する共通ライブラリ。各ツールはデバイス固有の差分だけを持ち、
転送と TS の土台はここに集約する。設計は DESIGN.md を参照。

## パッケージ

| パッケージ | 内容 |
|---|---|
| `usbdev` | USB の ID / Endpoint / ControlCall / Mock (OS 非依存) |
| `usbfs` | Linux の usbdevfs を ioctl で直接使う転送 (探索・記述子・制御・バルク・割り込み・Stream 受信)。出自は waya0125/recfriio (MIT) |
| `winusb` | Windows の WinUSB 転送 (usbfs と同形の Device API) |
| `ts` | MPEG-TS の共通処理 (Packetizer、192 バイト単位の切り分け、健全性の集計) |

## ライセンス

MIT License (全文は LICENSE ファイルを参照)
