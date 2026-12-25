package types

const (
	SESSION_EXPIRE_DURATION_HOURS    = 6
	SESSION_SLIDE_INTERVAL_MINUTES   = 5
	SESSION_COOKIE_REFRESH_MINUTES   = 30
	AUTOREMOVE_UNUSED_SPACE_HOURS    = 1
	LOG_RETENTION_DAYS               = 90
	ORPHAN_TMP_FILE_MAX_AGE_MINUTES  = 60
	ORPHAN_FILE_GRACE_PERIOD_SECONDS = 60
	WHEN_SPACENAME_EMPTY             = "새 space"
	WHEN_USERNAME_EMPTY              = "참여자 "

	DEFAULT_MAX_UPLOAD_MB       = 300
	DEFAULT_MAX_TOTAL_UPLOAD_MB = 2048
	MAX_SPACES                  = 1000
	MAX_CHATS_PER_SPACE      = 2000
	MAX_WS_CLIENTS_PER_SPACE = 500
	MAX_SPACENAME_RUNES      = 60
	MAX_USERNAME_RUNES       = 30
	MAX_CHAT_RUNES           = 500
	MAX_TEXT_TITLE_RUNES     = 100
	MAX_TEXT_CONTENT_RUNES   = 20000
	MAX_PIN_RUNES            = 20

	WS_PING_INTERVAL_SECONDS = 30
	WS_PONG_WAIT_SECONDS     = 60
	WS_WRITE_WAIT_SECONDS    = 10
	WS_MAX_MESSAGE_BYTES     = 4096
)

var AllowedEmojis = map[string]bool{
	"👍": true,
	"❤️": true,
	"👏": true,
	"❓": true,
	"😂": true,
	"🔥": true,
	"🎉": true,
	"👀": true,
}

var (
	// KR default values, updated by messages.json when present
	SERVICE_NAME   string = "cciicc.cc"
	SERVICE_DETAIL string = "주제나 아이디어를 쉽게 공유할 수 있어요. 교육현장이나 회의 등의 환경에서 도움이 될거예요. 간편하게 익명으로 채팅을 할 수도 있어요."
	FOOTER_TERMS   string = "이용약관 및 개인정보 처리방침"

	MAIN_NEXT_UP string = "이어서 시작하기"
	MAIN_HOST    string = "새로운 space 생성하기"
	MAIN_GUEST   string = "코드 입력하여 입장하기"

	HOST_DETAIL          string = "host로 시작하기"
	HOST_SPACENAME       string = "space 이름"
	HOST_SPACENAME_INPUT string = "space 이름을 지정하세요. 예) 회의실"
	HOST_USERNAME        string = "당신의 닉네임"
	HOST_USERNAME_INPUT  string = "당신의 닉네임을 입력하세요"
	HOST_FORM_BUTTON     string = "space 생성하기"

	GUEST_DETAIL         string = "guest로 시작하기"
	GUEST_SPACEID        string = "space ID 입력"
	GUEST_SPACEID_INPUT  string = "host가 제공한 space ID를 입력하세요. 예) "
	GUEST_USERNAME       string = "당신의 닉네임"
	GUEST_USERNAME_INPUT string = "당신의 닉네임을 입력하세요"
	GUEST_FORM_BUTTON    string = "space 입장하기"

	CONTENT_VIEW_COUNT string = "회 조회"
	CONTENT_ORDER      string = "정렬"
	CONTENT_SEND       string = "전송"

	ERROR_TITLE   string = "Error"
	ERROR_CONTENT string = "오류가 발생하였음. 유효하지 않은 주소이거나 정상적이지 못한 동작임."
	ERROR_MAIN    string = "새 출발 하기"
)
