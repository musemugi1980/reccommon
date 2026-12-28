// SPDX-License-Identifier: MIT
// Copyright (c) 2026 musemugi1980

// Package isdbt は ISDB-T の共通の小物 (チャンネルと周波数の対応など)。
package isdbt

import "fmt"

// UHFChannelFreqKHz は地上波の物理チャンネル (13–52) の中心周波数を
// kHz で返す (ch13 = 473143 kHz、6 MHz 間隔)。
func UHFChannelFreqKHz(ch int) (uint32, error) {
	if ch < 13 || ch > 52 {
		return 0, fmt.Errorf("UHF チャンネル %d が範囲外 (13–52)", ch)
	}
	return uint32(473143 + (ch-13)*6000), nil
}

// UHFChannelForFreqKHz は中心周波数 (kHz) から UHF 物理チャンネルを
// 逆引きする。どのチャンネルの中心とも 500 kHz 以内で合わなければ
// エラー。
func UHFChannelForFreqKHz(freqKHz uint32) (int, error) {
	for ch := 13; ch <= 52; ch++ {
		center, _ := UHFChannelFreqKHz(ch)
		diff := int64(freqKHz) - int64(center)
		if diff < 0 {
			diff = -diff
		}
		if diff <= 500 {
			return ch, nil
		}
	}
	return 0, fmt.Errorf("周波数 %d kHz に対応する UHF チャンネルがない", freqKHz)
}
