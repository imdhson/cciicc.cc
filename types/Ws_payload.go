package types

import "time"

type Sp_ws_type_init struct {
	Sp_ws_type  string `json:"Sp_ws_type"`
	OnlineCount int    `json:"OnlineCount"`
	Space
}

func New_Sp_ws_type_init(space Space, onlineCount int) Sp_ws_type_init {
	return Sp_ws_type_init{
		Sp_ws_type:  "init",
		OnlineCount: onlineCount,
		Space:       space.PublicCopy(),
	}
}

type Sp_ws_type_chat struct {
	Sp_ws_type     string `json:"Sp_ws_type"`
	Sp_c_id        int    `json:"Sp_c_id"`
	Sp_c_content   string `json:"Sp_c_content"`
	Sp_c_guestname string `json:"Sp_c_guestname"`
	Sp_c_is_host   bool   `json:"Sp_c_is_host"`
	Sp_c_timestamp string `json:"Sp_c_timestamp"`
}

type Sp_ws_type_file_new struct {
	Sp_ws_type      string         `json:"Sp_ws_type"`
	Sp_file_type    Sp_file_status `json:"Sp_file_type"`
	Sp_file_status  Sp_file_status `json:"Sp_file_status"`
	Sp_file_ext     string         `json:"Sp_file_ext"`
	Sp_file_name    string         `json:"Sp_file_name"`
	Sp_file_size    int64          `json:"Sp_file_size,omitempty"`
	Sp_file_sha256  string         `json:"Sp_file_sha256,omitempty"`
	Sp_file_context int            `json:"Sp_file_context"`
	Sp_file_version int64          `json:"Sp_file_version"`
}

type Sp_ws_type_file_context struct {
	Sp_ws_type      string         `json:"Sp_ws_type"`
	Sp_file_context string         `json:"Sp_file_context"`
	Sp_file_type    Sp_file_status `json:"Sp_file_type"`
}

type Sp_ws_type_text_update struct {
	Sp_ws_type      string         `json:"Sp_ws_type"`
	Sp_file_status  Sp_file_status `json:"Sp_file_status"`
	Sp_text_title   string         `json:"Sp_text_title"`
	Sp_text_content string         `json:"Sp_text_content"`
	Sp_file_version int64          `json:"Sp_file_version"`
}

type Sp_ws_type_emoji struct {
	Sp_ws_type string `json:"Sp_ws_type"`
	Emoji      string `json:"Emoji"`
}

type Sp_ws_type_media_sync struct {
	Sp_ws_type  string  `json:"Sp_ws_type"`
	CurrentTime float64 `json:"CurrentTime"`
	IsPaused    bool    `json:"IsPaused"`
	UpdatedAt   int64   `json:"UpdatedAt"`
}

type Sp_ws_type_presence struct {
	Sp_ws_type  string `json:"Sp_ws_type"`
	OnlineCount int    `json:"OnlineCount"`
}

type Sp_ws_type_space_closed struct {
	Sp_ws_type string `json:"Sp_ws_type"`
	Reason     string `json:"Reason"`
}

func New_Sp_ws_type_emoji(emoji string) Sp_ws_type_emoji {
	return Sp_ws_type_emoji{
		Sp_ws_type: "emoji",
		Emoji:      emoji,
	}
}

func New_Sp_ws_type_chat(sp_c_guestname string, sp_c_content string) Sp_ws_type_chat {
	return Sp_ws_type_chat{
		Sp_ws_type:     "chat",
		Sp_c_guestname: sp_c_guestname,
		Sp_c_content:   sp_c_content,
	}
}

func New_Sp_ws_type_chat_full(chat Sp_chat) Sp_ws_type_chat {
	return Sp_ws_type_chat{
		Sp_ws_type:     "chat",
		Sp_c_id:        chat.Sp_c_id,
		Sp_c_guestname: chat.Sp_c_guestname,
		Sp_c_content:   chat.Sp_c_content,
		Sp_c_is_host:   chat.Sp_c_is_host,
		Sp_c_timestamp: chat.Sp_c_timestamp,
	}
}

func New_Sp_ws_type_file_new(sp_file_type Sp_file_status) Sp_ws_type_file_new {
	return Sp_ws_type_file_new{
		Sp_ws_type:      "file_new",
		Sp_file_type:    sp_file_type,
		Sp_file_status:  sp_file_type,
		Sp_file_context: 1,
		Sp_file_version: time.Now().UnixNano(),
	}
}

func New_Sp_ws_type_file_new_detail(sp_file_type Sp_file_status, ext, name string, size int64, sha256Hex string, version int64) Sp_ws_type_file_new {
	return Sp_ws_type_file_new{
		Sp_ws_type:      "file_new",
		Sp_file_type:    sp_file_type,
		Sp_file_status:  sp_file_type,
		Sp_file_ext:     ext,
		Sp_file_name:    name,
		Sp_file_size:    size,
		Sp_file_sha256:  sha256Hex,
		Sp_file_context: 1,
		Sp_file_version: version,
	}
}

func New_Sp_ws_type_file_context(sp_file_type Sp_file_status, sp_file_context string) Sp_ws_type_file_context {
	return Sp_ws_type_file_context{
		Sp_ws_type:      "file_context",
		Sp_file_context: sp_file_context,
		Sp_file_type:    sp_file_type,
	}
}

func New_Sp_ws_type_text_update(title, content string, version int64) Sp_ws_type_text_update {
	return Sp_ws_type_text_update{
		Sp_ws_type:      "text_update",
		Sp_file_status:  SP_FILESTATUS_TEXT,
		Sp_text_title:   title,
		Sp_text_content: content,
		Sp_file_version: version,
	}
}

func New_Sp_ws_type_media_sync(currentTime float64, isPaused bool) Sp_ws_type_media_sync {
	return Sp_ws_type_media_sync{
		Sp_ws_type:  "media_sync",
		CurrentTime: currentTime,
		IsPaused:    isPaused,
		UpdatedAt:   time.Now().UnixMilli(),
	}
}

func New_Sp_ws_type_presence(count int) Sp_ws_type_presence {
	return Sp_ws_type_presence{
		Sp_ws_type:  "presence",
		OnlineCount: count,
	}
}

func New_Sp_ws_type_space_closed(reason string) Sp_ws_type_space_closed {
	return Sp_ws_type_space_closed{
		Sp_ws_type: "space_closed",
		Reason:     reason,
	}
}
