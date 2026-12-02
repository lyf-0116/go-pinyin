package pinyin

import (
	"regexp"
	"strings"
)

// Meta
const (
	Version   = "0.21.0"
	Author    = "mozillazg, 闲耘"
	License   = "MIT"
	Copyright = "Copyright (c) 2016 mozillazg, 闲耘"
)

// 拼音风格(推荐)
const (
	Normal      = 0 // 普通风格，不带声调（默认风格）。如： zhong guo
	Tone        = 1 // 声调风格1，拼音声调在韵母第一个字母上。如： zhōng guó
	Tone2       = 2 // 声调风格2，即拼音声调在各个韵母之后，用数字 [1-4] 进行表示。如： zho1ng guo2
	Tone3       = 8 // 声调风格3，即拼音声调在各个拼音之后，用数字 [1-4] 进行表示。如： zhong1 guo2
	Initials    = 3 // 声母风格，只返回各个拼音的声母部分。如： zh g 。注意：不是所有的拼音都有声母
	FirstLetter = 4 // 首字母风格，只返回拼音的首字母部分。如： z g
	Finals      = 5 // 韵母风格，只返回各个拼音的韵母部分，不带声调。如： ong uo
	FinalsTone  = 6 // 韵母风格1，带声调，声调在韵母第一个字母上。如： ōng uó
	FinalsTone2 = 7 // 韵母风格2，带声调，声调在各个韵母之后，用数字 [1-4] 进行表示。如： o1ng uo2
	FinalsTone3 = 9 // 韵母风格3，带声调，声调在各个拼音之后，用数字 [1-4] 进行表示。如： ong1 uo2
)

// 拼音风格(兼容之前的版本)
const (
	NORMAL       = Normal
	TONE         = Tone
	TONE2        = Tone2
	INITIALS     = Initials
	FIRST_LETTER = FirstLetter
	FINALS       = Finals
	FINALS_TONE  = FinalsTone
	FINALS_TONE2 = FinalsTone2
)

// 声母表
var initialArray = strings.Split(
	"b,p,m,f,d,t,n,l,g,k,h,j,q,x,r,zh,ch,sh,z,c,s",
	",",
)

// 匹配使用数字标识声调的字符的正则表达式
var reTone2 = regexp.MustCompile("([aeoiuvnm])([1-4])$")

// 匹配 Tone2 中标识韵母声调的正则表达式
var reTone3 = regexp.MustCompile("^([a-z]+)([1-4])([a-z]*)$")

// Args 配置信息
type Args struct {
	Style     int    // 拼音风格（默认： Normal)
	Heteronym bool   // 是否启用多音字模式（默认：禁用）
	Separator string // Slug 中使用的分隔符（默认：-)

	// 处理没有拼音的字符（默认忽略没有拼音的字符）
	// 函数返回的 slice 的长度为0 则表示忽略这个字符
	Fallback func(r rune, a Args) []string
}

// Style 默认配置：风格
var Style = Normal

// Heteronym 默认配置：是否启用多音字模式
var Heteronym = false

// Separator 默认配置： `Slug` 中 Join 所用的分隔符
var Separator = "-"

// Fallback 默认配置: 如何处理没有拼音的字符(忽略这个字符)
var Fallback = func(r rune, a Args) []string {
	return []string{}
}

var finalExceptionsMap = map[string]string{
	"ū": "ǖ",
	"ú": "ǘ",
	"ǔ": "ǚ",
	"ù": "ǜ",
}
var reFinalExceptions = regexp.MustCompile("^(j|q|x)(ū|ú|ǔ|ù)$")
var reFinal2Exceptions = regexp.MustCompile("^(j|q|x)u(\\d?)$")

// 鼻音（没有声母），韵母处理时不需要去掉声母部分。
// 注意 m̄/m̀ 是由 m 与组合声调符拼成的多 rune 字符串。
var nasalSet = map[string]struct{}{
	"m̄": {}, "ḿ": {}, "m̀": {},
	"ń": {}, "ň": {}, "ǹ": {},
}

// 判断带声调的原始拼音是否为鼻音。
func isNasal(p string) bool {
	for nasal := range nasalSet {
		if strings.Contains(p, nasal) {
			return true
		}
	}
	return false
}

// NewArgs 返回包含默认配置的 `Args`
func NewArgs() Args {
	return Args{Style, Heteronym, Separator, Fallback}
}

// 获取单个拼音中的声母
func initial(p string) string {
	s := ""
	for _, v := range initialArray {
		if strings.HasPrefix(p, v) {
			s = v
			break
		}
	}
	return s
}

// 获取单个拼音中的韵母
func final(p string) string {
	n := initial(p)
	if n == "" {
		return handleYW(p)
	}

	// 特例 j/q/x
	matches := reFinalExceptions.FindStringSubmatch(p)
	// jū -> jǖ
	if len(matches) == 3 && matches[1] != "" && matches[2] != "" {
		v, _ := finalExceptionsMap[matches[2]]
		return v
	}
	// ju -> jv, ju1 -> jv1
	p = reFinal2Exceptions.ReplaceAllString(p, "${1}v$2")
	return strings.Join(strings.SplitN(p, n, 2), "")
}

// 处理 y, w
func handleYW(p string) string {
	// 特例 y/w
	if strings.HasPrefix(p, "yu") {
		p = "v" + p[2:] // yu -> v
	} else if strings.HasPrefix(p, "yi") {
		p = p[1:] // yi -> i
	} else if strings.HasPrefix(p, "y") {
		p = "i" + p[1:] // y -> i
	} else if strings.HasPrefix(p, "wu") {
		p = p[1:] // wu -> u
	} else if strings.HasPrefix(p, "w") {
		p = "u" + p[1:] // w -> u
	}
	return p
}

func toFixed(p string, a Args) string {
	if a.Style == Initials {
		return initial(p)
	}
	origP := p

	// 替换拼音中的带声调字符。
	// phoneticSymbol 中既包含单 rune 的带声调字符（如 ā），
	// 也包含由基础字符与组合声调符拼成的多 rune 字符（如 m̄、ê̄），
	// 后者需要把相邻的基础字符与组合声调符合并后再查表。
	py := ""
	runes := []rune(p)
	for i := 0; i < len(runes); i++ {
		base := string(runes[i])
		if i+1 < len(runes) {
			combined := base + string(runes[i+1])
			if symbol, ok := phoneticSymbol[combined]; ok {
				i++
				py += convertPhoneticSymbol(combined, symbol, a)
				continue
			}
		}
		symbol, ok := phoneticSymbol[base]
		if !ok {
			py += base
			continue
		}
		py += convertPhoneticSymbol(base, symbol, a)
	}
	return finishStyle(py, origP, a)
}

// 按风格转换单个带声调字符查表得到的声调表示。
func convertPhoneticSymbol(m, symbol string, a Args) string {
	switch a.Style {
	// 不包含声调
	case Normal, FirstLetter, Finals:
		// 去掉声调: a1 -> a；没有数字声调的符号（如 v、m）原样返回
		if loc := reTone2.FindStringSubmatchIndex(symbol); loc != nil {
			m = symbol[loc[2]:loc[3]]
		} else {
			m = symbol
		}
	case Tone2, FinalsTone2, Tone3, FinalsTone3:
		// 返回使用数字标识声调的字符
		m = symbol
	default:
		// 声调在头上
	}
	return m
}

// 处理依赖整个拼音的风格：Tone3 的声调移位、FirstLetter 与韵母风格。
func finishStyle(py, origP string, a Args) string {
	switch a.Style {
	// 将声调移动到最后
	case Tone3, FinalsTone3:
		py = reTone3.ReplaceAllString(py, "$1$3$2")
	}
	switch a.Style {
	// 首字母
	case FirstLetter:
		if py != "" {
			py = string([]rune(py)[0])
		}
	// 韵母
	case Finals, FinalsTone, FinalsTone2, FinalsTone3:
		// 鼻音没有声母，不需要再去掉声母部分
		if !isNasal(origP) {
			py = final(py)
		}
	}
	return py
}

// pinyinItem 是一个候选拼音，并记录它的来源。
// 来自字典的候选拼音需要按风格做转换，来自 Fallback 的候选拼音原样返回。
type pinyinItem struct {
	value    string
	fallback bool
}

// 对候选拼音做最终定序：先按是否启用多音字决定是否截断为第一个，
// 再按风格转换并去重，保证同字在不同风格下候选条数稳定。
func settle(items []pinyinItem, a Args) []string {
	if !a.Heteronym && len(items) > 0 {
		items = items[:1]
	}
	result := []string{}
	seen := make(map[string]struct{})
	for _, item := range items {
		value := item.value
		if !item.fallback {
			value = toFixed(value, a)
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

// SinglePinyin 把单个 `rune` 类型的汉字转换为拼音.
func SinglePinyin(r rune, a Args) []string {
	if a.Fallback == nil {
		a.Fallback = Fallback
	}
	value, ok := PinyinDict[int(r)]
	items := []pinyinItem{}
	if ok {
		for _, py := range strings.Split(value, ",") {
			items = append(items, pinyinItem{value: py})
		}
	} else {
		for _, py := range a.Fallback(r, a) {
			items = append(items, pinyinItem{value: py, fallback: true})
		}
	}
	return settle(items, a)
}

// Pinyin 汉字转拼音，支持多音字模式.
func Pinyin(s string, a Args) [][]string {
	pys := [][]string{}
	for _, r := range s {
		py := SinglePinyin(r, a)
		if len(py) > 0 {
			pys = append(pys, py)
		}
	}
	return pys
}

// LazyPinyin 汉字转拼音，与 `Pinyin` 的区别是：
// 返回值类型不同，并且每个汉字只取第一个音。
// 注意：这里不会改写调用方传入的 Heteronym，取第一个音由投影完成。
func LazyPinyin(s string, a Args) []string {
	pys := []string{}
	for _, r := range s {
		values := SinglePinyin(r, a)
		if len(values) > 0 {
			pys = append(pys, values[0])
		}
	}
	return pys
}

// Slug join `LazyPinyin` 的返回值.
// 建议改用 https://github.com/mozillazg/go-slugify
func Slug(s string, a Args) string {
	separator := a.Separator
	if separator == "" {
		separator = Separator
	}
	return strings.Join(LazyPinyin(s, a), separator)
}

// Convert 跟 Pinyin 的唯一区别就是 a 参数可以是 nil
func Convert(s string, a *Args) [][]string {
	if a == nil {
		args := NewArgs()
		a = &args
	}
	return Pinyin(s, *a)
}

// LazyConvert 跟 LazyPinyin 的唯一区别就是 a 参数可以是 nil
func LazyConvert(s string, a *Args) []string {
	if a == nil {
		args := NewArgs()
		a = &args
	}
	return LazyPinyin(s, *a)
}
