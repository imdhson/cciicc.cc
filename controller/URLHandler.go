package controller

import (
	"log"
	"net/http"
	"path"
	"strings"

	"cciicc/service"
	"cciicc/types"
)

func URLHandler(w http.ResponseWriter, r *http.Request) {
	cleanedPath := path.Clean("/" + r.URL.Path)
	now_url_sliced := strings.Split(strings.ToLower(cleanedPath), "/")
	now_url_sliced = append(now_url_sliced, "", "") // 인덱스 초과 방지용
	now_url_sliced = now_url_sliced[1:]

	switch now_url_sliced[0] {
	case "":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		MainHandler(w, r)
	case "host":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		HostHandler(w, r)
	case "guest":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		GuestHandler(w, r, now_url_sliced[1])
	case "error":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		ErrorPageHandler(w, r)
	case "terms":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		TermsHandler(w, r)
	case "privacy":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		http.Redirect(w, r, "/terms#privacy", http.StatusMovedPermanently)
	case "assets":
		if strings.EqualFold(cleanedPath, "/assets/terms.html") {
			http.Redirect(w, r, "/terms", http.StatusMovedPermanently)
			return
		}
		AssetsHanlder(w, r, cleanedPath)
	case "space":
		handleSpaceRoutes(w, r, now_url_sliced)
	case "ws":
		ws_hub := types.GetInstance_ws_hub()
		WebSocketHandler(ws_hub, w, r)
	case "favicon.ico":
		AssetsHanlder(w, r, "/assets/brand/favicon.ico")
	case "robots.txt":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("User-agent: *\nDisallow: /space/\nDisallow: /ws\n"))
	default:
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		GuestHandler(w, r, now_url_sliced[0]) // url/guest/id 와 같으나 간소화된 url도 지원함
	}
}

func handleSpaceRoutes(w http.ResponseWriter, r *http.Request, now_url_sliced []string) {
	switch now_url_sliced[1] {
	case "create", "join", "close":
		// Skip sliding cookie refresh on creation, join, and explicit close
	default:
		RefreshSessionCookieIfNeeded(w, r)
	}

	switch now_url_sliced[1] {
	case "":
		SpaceHandler(w, r, now_url_sliced[1])
	case "create":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_create_space(w, r)
	case "join":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_join_space(w, r)
	case "json":
		SpaceJSONHandler(w, r)
	case "file":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		SpaceFileHandler(w, r)
	case "mediasync":
		PostHandler_media_sync(w, r)
	case "filecontext":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_file_context(w, r)
	case "addcomment":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_chat(w, r)
	case "addfile":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_file(w, r)
	case "addtext":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_text(w, r)
	case "addemoji":
		PostHandler_emoji(w, r)
	case "export":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		ExportHandler(w, r)
	case "close":
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		PostHandler_close_space(w, r)
	default:
		log.Printf("%v/%v", service.GetIP(r), now_url_sliced)
		SpaceContentHandler(w, r, now_url_sliced[1])
	}
}
