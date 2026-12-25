package controller

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"cciicc/service"
	"cciicc/types"
)

func formatExportTimestamp(ts string) string {
	if ts == "" {
		return ""
	}
	if parsed, err := time.Parse(time.RFC3339, ts); err == nil {
		return parsed.Format("2006-01-02 15:04:05 UTC")
	}
	return ts
}

func ExportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := RequireHostSession(r)
	if !ok {
		http.Error(w, "user is not host", http.StatusForbidden)
		return
	}

	space, success := service.GetSpaceSnapshot(user.User_related_spaceid)
	if !success {
		http.Error(w, "Space not found", http.StatusNotFound)
		return
	}

	safeID := filepath.Base(space.Sp_id)
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "json"
	}

	switch format {
	case "md", "markdown":
		var b strings.Builder
		b.WriteString(fmt.Sprintf("# %s (`%s`)\n\n", space.Sp_name, space.Sp_id))
		b.WriteString(fmt.Sprintf("- 내보낸 시각: %s\n", time.Now().Format("2006-01-02 15:04:05")))
		b.WriteString(fmt.Sprintf("- 누적 조회수: %d\n", space.Sp_view))
		if space.Sp_file_name != "" && space.Sp_file_status != types.SP_FILESTATUS_NONE && space.Sp_file_status != types.SP_FILESTATUS_TEXT {
			b.WriteString(fmt.Sprintf("- 마지막 공유 파일: %s\n", space.Sp_file_name))
		}
		if space.Sp_text_content != "" {
			b.WriteString("\n## 공유된 텍스트 / 공지\n\n")
			if space.Sp_text_title != "" {
				b.WriteString("### " + space.Sp_text_title + "\n\n")
			}
			b.WriteString(space.Sp_text_content + "\n")
		}
		b.WriteString("\n## 채팅 기록\n\n")
		if len(space.Sp_chats) == 0 {
			b.WriteString("_기록된 채팅이 없습니다._\n")
		} else {
			for _, c := range space.Sp_chats {
				role := ""
				if c.Sp_c_is_host {
					role = " `[HOST]`"
				}
				ts := ""
				if formatted := formatExportTimestamp(c.Sp_c_timestamp); formatted != "" {
					ts = fmt.Sprintf(" (%s)", formatted)
				}
				b.WriteString(fmt.Sprintf("- **%s**%s%s: %s\n", c.Sp_c_guestname, role, ts, c.Sp_c_content))
			}
		}

		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cciicc_%s_record.md"`, safeID))
		_, _ = w.Write([]byte(b.String()))

	case "txt", "text":
		var b strings.Builder
		b.WriteString(fmt.Sprintf("=== %s (%s) ===\n", space.Sp_name, space.Sp_id))
		b.WriteString(fmt.Sprintf("내보낸 시각: %s | 조회수: %d\n\n", time.Now().Format("2006-01-02 15:04:05"), space.Sp_view))
		if space.Sp_text_content != "" {
			b.WriteString("[공유된 텍스트 / 공지]\n")
			if space.Sp_text_title != "" {
				b.WriteString(space.Sp_text_title + "\n")
			}
			b.WriteString(space.Sp_text_content + "\n\n")
		}
		b.WriteString("[채팅 기록]\n")
		if len(space.Sp_chats) == 0 {
			b.WriteString("(기록된 채팅이 없습니다)\n")
		} else {
			for _, c := range space.Sp_chats {
				role := ""
				if c.Sp_c_is_host {
					role = " [HOST]"
				}
				ts := ""
				if formatted := formatExportTimestamp(c.Sp_c_timestamp); formatted != "" {
					ts = "[" + formatted + "] "
				}
				b.WriteString(fmt.Sprintf("%s%s%s: %s\n", ts, c.Sp_c_guestname, role, c.Sp_c_content))
			}
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cciicc_%s_record.txt"`, safeID))
		_, _ = w.Write([]byte(b.String()))

	default:
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cciicc_%s_record.json"`, safeID))
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		_ = enc.Encode(space)
	}
}
