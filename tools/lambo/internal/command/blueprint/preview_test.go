package blueprint

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestPreviewRefreshesOnlyLocalHTML(t *testing.T) {
	root := setupProject(t)
	c := samplePlainContract()
	c.Fields[0].Description = "名称的业务含义"
	writeContract(t, root, c)
	for _, command := range []string{"draft", "review", "freeze"} {
		if out, err := run(t, command, c.Name); err != nil {
			t.Fatalf("%s 失败：%v\n%s", command, err, out)
		}
	}
	paths := mustLayout(t, c.Name)
	read := func(path string) []byte {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("读取 %s：%v", path, err)
		}
		return body
	}
	if draft := string(read(paths.Preview)); !strings.Contains(draft, c.Hash()) || !strings.Contains(draft, c.Fields[0].Description) {
		t.Fatal("起草未生成契约摘要与字段备注对应的预览")
	}
	snapshots := map[string][]byte{
		paths.Draft: read(paths.Draft), paths.Schema: read(paths.Schema),
		paths.Review: read(paths.Review), paths.Frozen: read(paths.Frozen),
	}
	c.Version = "2.0.0"
	c.Requirement = "草稿备注 <b>保留为文本</b>"
	writeContract(t, root, c)
	if out, err := run(t, "preview", c.Name); err != nil {
		t.Fatalf("刷新预览失败：%v\n%s", err, out)
	}
	body := string(read(paths.Preview))
	if !strings.Contains(body, c.Hash()) || !strings.Contains(body, "&lt;b&gt;保留为文本&lt;/b&gt;") {
		t.Fatal("预览没有刷新到当前契约或没有转义输入")
	}
	for path, before := range snapshots {
		if !bytes.Equal(before, read(path)) {
			t.Fatalf("刷新预览改变了设计记录 %s", path)
		}
	}
}
