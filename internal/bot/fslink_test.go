package bot

import (
	"strings"
	"testing"
)

// 用 Pan123Movie 频道的真实消息文本，验证「秒传码落库 → 前端回传 → 后端分流解析」整条链。
const realMsgText = "都市古仙医 (2024) S01 E237\n🏷️标签：#都市古仙医 #动画\n📺类型：国漫\n" +
	"🖼️版本：2160p.WEB-DL.H.265.SDR.8bit.25fps.AAC 2.0\n💾体积：0.26 GB\n" +
	"🔗分享链接：`123FSLinkV2$73a9292f92006fcda3dbba33936e5d98#275728058#都市古仙医.2024.S01E237.第237集.2160p.WEB-DL.SDR.H.265.8-bit.25fps.AAC 2.0 {tmdb-273263}.mkv`"

func TestFsLinkRoundTrip(t *testing.T) {
	links := extract123LinksFromFullText(realMsgText)
	if len(links) == 0 {
		t.Fatal("extract123LinksFromFullText 未提取到秒传码")
	}
	codes := make([]string, 0, len(links))
	for _, l := range links {
		if c := strings.TrimSpace(l); c != "" {
			codes = append(codes, c)
		}
	}
	stored := fsLinkPrefix + strings.Join(codes, "\n")

	got, ok := parseFsLinkField(stored)
	if !ok {
		t.Fatal("parseFsLinkField 未识别 fslink: 前缀")
	}
	if len(got) != len(codes) {
		t.Fatalf("码数量不一致: got %d want %d", len(got), len(codes))
	}
	for i := range got {
		if got[i] != codes[i] {
			t.Fatalf("第 %d 条码不一致:\n got=%q\nwant=%q", i, got[i], codes[i])
		}
	}

	// 解析成文件条目：必须能拿到 1 个文件、大小正确、路径含片名
	entries := parseShareLink(got[0])
	if len(entries) != 1 {
		t.Fatalf("parseShareLink 解析出 %d 个文件，期望 1", len(entries))
	}
	if entries[0].Size != 275728058 {
		t.Fatalf("文件大小解析错误: %d", entries[0].Size)
	}
	if !strings.Contains(entries[0].Path, "都市古仙医") {
		t.Fatalf("文件路径不含片名: %q", entries[0].Path)
	}
	if !entries[0].IsV2Etag {
		t.Fatal("V2 etag 标记丢失")
	}
}

func TestParseFsLinkFieldNotFsLink(t *testing.T) {
	if _, ok := parseFsLinkField("https://1840976528.share.123pan.cn/123pan/cHCOTd-T89X"); ok {
		t.Fatal("普通分享链接被误判为秒传码字段")
	}
	if _, ok := parseFsLinkField(""); ok {
		t.Fatal("空字段被误判为秒传码字段")
	}
}
