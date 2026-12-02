package pinyin

import (
	"reflect"
	"testing"
)

// Fallback 返回的候选拼音不能被风格化二次处理（截断、去数字、取首字母等）。
func TestFallbackNotStyled(t *testing.T) {
	fallback := func(r rune, a Args) []string {
		return []string{"abc1", "def2"}
	}
	cases := []struct {
		style  int
		expect []string
	}{
		{Normal, []string{"abc1", "def2"}},
		{Tone2, []string{"abc1", "def2"}},
		{FirstLetter, []string{"abc1", "def2"}},
		{Finals, []string{"abc1", "def2"}},
		{Initials, []string{"abc1", "def2"}},
	}
	for _, tc := range cases {
		got := SinglePinyin('ア', Args{Style: tc.style, Heteronym: true, Fallback: fallback})
		if !reflect.DeepEqual(got, tc.expect) {
			t.Errorf("style %d: expected %q, got %q", tc.style, tc.expect, got)
		}
	}
}

// 同一个字在不同风格下，候选拼音的条数必须稳定，避免建索引时错位。
func TestHeteronymCountStableAcrossStyles(t *testing.T) {
	// 长： zhǎng, cháng，两个音在各风格下都能区分，候选条数必须稳定为 2。
	// Finals/FinalsTone* 只取韵母，两个音的韵母都是 ang，合并为 1 条是预期行为。
	styles := []int{Normal, Tone, Tone2, Tone3, Initials, FirstLetter}
	for _, style := range styles {
		got := SinglePinyin('长', Args{Style: style, Heteronym: true})
		if len(got) != 2 {
			t.Errorf("style %d: expected 2 candidates, got %q", style, got)
		}
	}

	finals := SinglePinyin('长', Args{Style: Finals, Heteronym: true})
	if !reflect.DeepEqual(finals, []string{"ang"}) {
		t.Errorf("expected same final to dedupe to [ang], got %q", finals)
	}
}

// 非多音字模式下，字典与 Fallback 两路都只取第一个候选，且 Fallback 不被风格化。
func TestSinglePinyinTruncationAndSource(t *testing.T) {
	if got := SinglePinyin('中', Args{Style: FirstLetter}); !reflect.DeepEqual(got, []string{"z"}) {
		t.Errorf("dict first reading: expected [z], got %q", got)
	}
	a := Args{
		Style: FirstLetter,
		Fallback: func(r rune, a Args) []string {
			return []string{string(r)}
		},
	}
	if got := SinglePinyin('a', a); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("fallback passthrough: expected [a], got %q", got)
	}
}

// LazyPinyin 不应改写调用方传入的 Heteronym。
func TestLazyPinyinKeepsArgs(t *testing.T) {
	a := Args{Heteronym: true}
	_ = LazyPinyin("中国人", a)
	if !a.Heteronym {
		t.Errorf("LazyPinyin mutated Args.Heteronym to false")
	}

	got := LazyPinyin("中国人", Args{})
	expect := []string{"zhong", "guo", "ren"}
	if !reflect.DeepEqual(got, expect) {
		t.Errorf("expected %q, got %q", expect, got)
	}
}

// Separator 零值回落到包级默认；显式空串通过把包级默认置空实现。
func TestSlugSeparator(t *testing.T) {
	if got := Slug("中国人", Args{Separator: ","}); got != "zhong,guo,ren" {
		t.Errorf("explicit separator: expected zhong,guo,ren, got %q", got)
	}

	original := Separator
	Separator = ""
	defer func() { Separator = original }()
	if got := Slug("中国人", Args{Separator: ""}); got != "zhongguoren" {
		t.Errorf("empty separator: expected zhongguoren, got %q", got)
	}
}

// 鼻音（含 m̄/m̀ 这类组合声调字符）在韵母风格下保留整音，不再产生空串或游离声调符。
func TestNasalFinals(t *testing.T) {
	cases := []struct {
		r      rune
		style  int
		expect string
	}{
		{'嗯', Finals, "n"},
		{'嗯', FinalsTone2, "n2"},
		{'呣', Finals, "m"},
		{'呣', FinalsTone2, "m2"},
		{rune(0x5638), FinalsTone2, "u3"},
		{rune(0x5463), FinalsTone2, "m2"},
	}
	for _, tc := range cases {
		got := SinglePinyin(tc.r, Args{Style: tc.style})
		if len(got) != 1 || got[0] != tc.expect {
			t.Errorf("rune %x style %d: expected [%s], got %q", tc.r, tc.style, tc.expect, got)
		}
	}
}

// j/q/x 与 ü 相拼时，各韵母风格统一输出 v。
func TestJQXFinalV(t *testing.T) {
	cases := []struct {
		r      rune
		style  int
		expect string
	}{
		{'居', FinalsTone, "ǖ"},
		{'居', FinalsTone2, "v1"},
		{'居', FinalsTone3, "v1"},
		{'居', Finals, "v"},
		{'具', FinalsTone, "ǜ"},
		{'具', FinalsTone2, "v4"},
	}
	for _, tc := range cases {
		got := SinglePinyin(tc.r, Args{Style: tc.style})
		if len(got) != 1 || got[0] != tc.expect {
			t.Errorf("rune %q style %d: expected [%s], got %q", tc.r, tc.style, tc.expect, got)
		}
	}
}

// 多 rune 的带声调字符（m̄、ê̄ 等）不再输出空串或游离组合声调符。
func TestCombiningMarks(t *testing.T) {
	for _, style := range []int{Normal, Tone2, Tone3, FirstLetter, Finals, FinalsTone2} {
		got := SinglePinyin(rune(0x5638), Args{Style: style, Heteronym: true})
		for _, value := range got {
			if value == "" {
				t.Errorf("style %d produced empty candidate: %q", style, got)
			}
		}
	}
}

// 没有声母的拼音在 FirstLetter 风格下也要返回首字母，且不会 panic。
func TestFirstLetterNeverEmpty(t *testing.T) {
	cases := []struct {
		r      rune
		expect string
	}{
		{'嗯', "n"},
		{'呣', "m"},
		{'衣', "y"},
		{'万', "w"},
	}
	for _, tc := range cases {
		got := SinglePinyin(tc.r, Args{Style: FirstLetter})
		if !reflect.DeepEqual(got, []string{tc.expect}) {
			t.Errorf("rune %q: expected [%s], got %q", tc.r, tc.expect, got)
		}
	}
}
