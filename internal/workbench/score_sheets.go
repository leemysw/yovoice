package workbench

import (
	"context"
	"os"
	"path/filepath"
	"yovoice/internal/diag"
	"yovoice/internal/msg"
	"yovoice/internal/schema"
	"yovoice/internal/score"
)

// ExportSheets 用用户装的 MuseScore 4 把编曲排成乐谱，写进 dir 下新建的“<名字> Sheets”文件夹：
// MIDI、MusicXML、总谱 PDF、各声部 PDF，吉他和贝斯另有六线谱 PDF。grid 是音符对齐到的每拍等分数（没对齐为 0），
// 三连音网格时让 MuseScore 找三连音。没装 MuseScore 4 时先报错，不建文件夹；中途失败时删掉建了一半的文件夹。返回文件夹路径。
func (w *Workbench) ExportSheets(ctx context.Context, s schema.Score, name, dir string, grid int) (string, error) {
	if info, e := os.Stat(dir); !filepath.IsAbs(dir) || e != nil || !info.IsDir() {
		return "", msg.Err(msg.ErrRequestInvalid, nil)
	}
	if e := schema.ValidateScore(&s); e != nil {
		return "", e
	}
	binary, e := score.FindMuseScore(ctx)
	if e != nil {
		return "", e
	}
	title := stemFileTitle(name)
	folder, e := exportFolder(dir, title+" Sheets")
	if e != nil {
		return "", e
	}
	sheets, e := score.WriteSheets(ctx, binary, s, folder, title, grid == 3 || grid == 6)
	diag.Log(w.Store.Root, "score.sheets", "tracks", len(s.Tracks), "files", len(sheets.Files), "error", diag.Error(e))
	if e != nil {
		_ = os.RemoveAll(folder)
		return "", e
	}
	return folder, nil
}
