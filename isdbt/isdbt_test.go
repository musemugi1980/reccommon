// SPDX-License-Identifier: MIT
// Copyright (c) 2026 musemugi1980

package isdbt

import "testing"

func TestUHFChannelFreq(t *testing.T) {
	f, err := UHFChannelFreqKHz(27)
	if err != nil || f != 557143 {
		t.Fatalf("ch27 = %d, %v", f, err)
	}
	if _, err := UHFChannelFreqKHz(12); err == nil {
		t.Fatal("ch12 は範囲外のはず")
	}
}
