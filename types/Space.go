package types

import (
	"fmt"
	"sync"
	"time"
)

type Spaces []Space

var (
	spaces   *Spaces
	SpacesMu sync.RWMutex
)

type Space struct {
	Sp_id           string         `json:"Sp_id"`
	Sp_name         string         `json:"Sp_name"`
	Sp_view         int            `json:"Sp_view"`
	Sp_lastupdate   time.Time      `json:"Sp_lastupdate"`
	Sp_chats        []Sp_chat      `json:"Sp_chats"`
	Sp_file_status  Sp_file_status `json:"Sp_file_status"`
	Sp_file_ext     string         `json:"Sp_file_ext"`
	Sp_file_name    string         `json:"Sp_file_name"`
	Sp_file_size    int64          `json:"Sp_file_size,omitempty"`
	Sp_file_sha256  string         `json:"Sp_file_sha256,omitempty"`
	Sp_file_context int            `json:"Sp_file_context"` // 파일의 위치: 페이지 등
	Sp_file_version int64          `json:"Sp_file_version,omitempty"`
	Sp_text_title   string         `json:"Sp_text_title,omitempty"`
	Sp_text_content string         `json:"Sp_text_content,omitempty"`
	Sp_media_time   float64        `json:"Sp_media_time,omitempty"`
	Sp_media_paused bool           `json:"Sp_media_paused,omitempty"`
	Sp_has_pin      bool           `json:"Sp_has_pin,omitempty"`
	Sp_pin_hash     string         `json:"Sp_pin_hash,omitempty"`
	Sp_pin_salt     string         `json:"Sp_pin_salt,omitempty"`
	Sp_created_at   time.Time      `json:"Sp_created_at,omitempty"`
}

// PublicCopy returns a deep copy of Space with sensitive PIN credentials stripped.
func (s Space) PublicCopy() Space {
	cp := s
	cp.Sp_pin_hash = ""
	cp.Sp_pin_salt = ""
	if s.Sp_chats != nil {
		cp.Sp_chats = make([]Sp_chat, len(s.Sp_chats))
		copy(cp.Sp_chats, s.Sp_chats)
	} else {
		cp.Sp_chats = []Sp_chat{}
	}
	return cp
}

type Sp_chat struct {
	Sp_c_id        int    `json:"Sp_c_id"`
	Sp_c_content   string `json:"Sp_c_content"`
	Sp_c_guestname string `json:"Sp_c_guestname"`
	Sp_c_is_host   bool   `json:"Sp_c_is_host,omitempty"`
	Sp_c_timestamp string `json:"Sp_c_timestamp,omitempty"`
}

func GetInstance_spaces() *Spaces {
	if spaces == nil {
		spaces = &Spaces{}
	}
	return spaces
}

// Remove_space deletes element at idx. Callers must hold SpacesMu.Lock().
func (spaces *Spaces) Remove_space(idx int) {
	if idx >= 0 && idx < len(*spaces) {
		fmt.Println("삭제중 space", idx)
		*spaces = append((*spaces)[:idx], (*spaces)[idx+1:]...)
	}
}

type Sp_file_status int

const (
	SP_FILESTATUS_NONE Sp_file_status = iota
	SP_FILESTATUS_PDF
	SP_FILESTATUS_AUDIO
	SP_FILESTATUS_IMAGE
	SP_FILESTATUS_VIDEO
	SP_FILESTATUS_TEXT
	SP_FILESTATUS_DOWNLOAD
)
