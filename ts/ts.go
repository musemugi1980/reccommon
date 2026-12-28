// SPDX-License-Identifier: MIT
// Copyright (c) 2026 musemugi1980

// Package ts は MPEG-TS の共通処理: バイト列のパケット化、
// 192 バイト単位 (タイムスタンプ 4 バイト + TS 188 バイト) の
// 切り分け、TS の健全性の集計。
package ts

// PacketSize は TS パケットの大きさ。
const PacketSize = 188

// UnitSize はタイムスタンプ付き単位の大きさ
// (タイムスタンプ 4 バイト + TS 188 バイト)。
const UnitSize = 192

// SyncByte は TS の同期バイト。
const SyncByte = 0x47

// Packetizer は届いたバイト列を 188 バイトの TS パケットに切る。
// 同期バイト 0x47 に合わない位置は読み飛ばして再同期する。
// (recgvmvpfz の internal/stream から移設)
type Packetizer struct {
	buf []byte
}

// Write はデータを足す。
func (p *Packetizer) Write(data []byte) {
	p.buf = append(p.buf, data...)
}

// Next は次の 1 パケットを返す。足りなければ nil。
// 返したスライスは次の呼び出しまで有効。
func (p *Packetizer) Next() []byte {
	for {
		if len(p.buf) < PacketSize {
			return nil
		}
		if p.buf[0] != SyncByte {
			// 次の同期バイトまで読み飛ばす。
			i := IndexSync(p.buf)
			if i < 0 {
				p.buf = p.buf[len(p.buf):]
				return nil
			}
			p.buf = p.buf[i:]
			continue
		}
		pkt := p.buf[:PacketSize]
		p.buf = p.buf[PacketSize:]
		return pkt
	}
}

// IndexSync は b の中の最初の同期バイトの位置を返す。
// なければ -1。
func IndexSync(b []byte) int {
	for i := 0; i < len(b); i++ {
		if b[i] == SyncByte {
			return i
		}
	}
	return -1
}

// TSStats は TS の集計結果 (recmb86 の internal/mb86 から移設)。
type TSStats struct {
	Units      int // 切り分けた 192 バイト単位の数
	Skipped    int // 位相探しで読み飛ばしたバイト数
	Packets    int // TS パケット数
	TEI        int // transport error indicator が立ったパケット
	Continuity int // 連続性カウンタの飛び (PID ごと)
	Duplicates int // 連続性カウンタが同じパケット (重複)
}

// resync は from 以降で単位の先頭を探す: 単位先頭 + 4 の同期
// バイトと、次の単位の同期バイト (データが届く範囲で) が両方
// 0x47 になる位置。見つからなければ -1。
func resync(data []byte, from int) int {
	for off := from; off+UnitSize <= len(data); off++ {
		if data[off+4] != SyncByte {
			continue
		}
		next := off + UnitSize + 4
		if next >= len(data) || data[next] == SyncByte {
			return off
		}
	}
	return -1
}

// StripUnits は 192 バイト単位の列からタイムスタンプを落として
// TS バイト列へ変換する。位相が合わない箇所は探し直して読み飛ばす。
func StripUnits(data []byte) ([]byte, TSStats) {
	var st TSStats
	var out []byte
	offset := 0
	for offset+UnitSize <= len(data) {
		if data[offset+4] == SyncByte {
			out = append(out, data[offset+4:offset+4+PacketSize]...)
			st.Units++
			offset += UnitSize
			continue
		}
		next := resync(data, offset+1)
		if next < 0 {
			st.Skipped += len(data) - offset
			break
		}
		st.Skipped += next - offset
		offset = next
	}
	return out, st
}

// CheckTS は TS バイト列 (188 バイトの倍数) の TEI と連続性を数える。
func CheckTS(tsData []byte, st *TSStats) {
	last := map[uint16]int{}
	st.Packets = len(tsData) / PacketSize
	for i := 0; i < st.Packets; i++ {
		p := tsData[i*PacketSize : (i+1)*PacketSize]
		if p[0] != SyncByte {
			continue
		}
		if p[1]&0x80 != 0 {
			st.TEI++
		}
		pid := uint16(p[1]&0x1F)<<8 | uint16(p[2])
		if pid == 0x1FFF {
			continue // ヌルパケットの連続性カウンタには意味がない
		}
		afc := (p[3] >> 4) & 0x03
		cc := int(p[3] & 0x0F)
		if afc == 0 || afc == 2 {
			continue // ペイロードなし (afc 0 は予約値)
		}
		prev, ok := last[pid]
		if !ok {
			last[pid] = cc
			continue
		}
		switch {
		case cc == prev:
			st.Duplicates++
		case cc != (prev+1)&0x0F:
			st.Continuity++
			last[pid] = cc
		default:
			last[pid] = cc
		}
	}
}
