package main

import (
	"regexp"
	"runtime"
	"strings"
	"sync/atomic"
)

// The program is written in Korean; this is its English. tr gives the words for the language of the screen. A test looks through the
// whole program and fails when a Korean text has no English here.

var inEnglish atomic.Bool

func tr(s string) string {
	if inEnglish.Load() {
		if e, ok := english[s]; ok {
			return e
		}
	}
	return s
}

// either is the word for Windows, or the one for the Mac.
func either(win, mac string) string {
	if onMac {
		return mac
	}
	return win
}

var onMac = runtime.GOOS == "darwin"

func appName() string { return tr("토큰캣") }

func promptNow() string {
	if inEnglish.Load() {
		return petPromptEnglish
	}
	return petPrompt
}

var reLong = regexp.MustCompile(`^(\d+)(시간|일)$`)

// limitName is a limit's label for the eye. Inside the program a label stays as it was made, in Korean, so that notes and warnings kept
// from before still belong to it.
func limitName(label string) string {
	if !inEnglish.Load() {
		return label
	}
	front, last := "", label
	if i := strings.LastIndex(label, " "); i >= 0 {
		front, last = label[:i], label[i+1:]
	}
	if m := reLong.FindStringSubmatch(last); m != nil {
		last = m[1] + map[string]string{"시간": "-hour", "일": "-day"}[m[2]]
	} else if e, ok := map[string]string{"주간": "weekly", "월간": "monthly", "하루": "daily"}[last]; ok {
		last = e
	} else {
		return label
	}
	if front == "" {
		return strings.ToUpper(last[:1]) + last[1:]
	}
	if e, ok := map[string]string{"채팅": "Chat", "자동완성": "Completions", "모델": "Model"}[front]; ok {
		front = e
	}
	return front + " " + last
}

// whose is a limit with its subscription's name before it.
func whose(s *Service, label string) string {
	l := limitName(label)
	if inEnglish.Load() && !strings.Contains(label, " ") {
		l = strings.ToLower(l)
	}
	return tr(s.Name) + " " + l
}

var english = map[string]string{
	"토큰캣": "TokenCat",
	// monitors
	"메뉴 막대": "menu bar", "창": "window", "주 모니터": "main monitor", "왼쪽 모니터": "left monitor", "오른쪽 모니터": "right monitor", "위쪽 모니터": "upper monitor", "아래쪽 모니터": "lower monitor",
	// rings and the small window
	"연결 필요": "not connected", "로그인 필요": "sign-in needed", "로그인 중": "signing in", "불러오기 실패": "failed to load", "입력 필요": "no data yet",
	"%s 리셋": "resets %s", "새로고침 중": "refreshing", "불러오는 중": "loading", "표시할 데이터가 없습니다": "No data yet",
	"%s 리셋 · %s": "resets %s · %s", "투명도 %d%%": "Transparency %d%%",
	"주간 한도 %.1f%%": "%.1f%% of weekly limit", "사용 없음": "no usage",
	// times
	"일요일": "Sun", "월요일": "Mon", "화요일": "Tue", "수요일": "Wed", "목요일": "Thu", "금요일": "Fri", "토요일": "Sat",
	"곧": "soon", "%d분 후": "in %dm", "%d시간 후": "in %dh", "%d일 후": "in %dd",
	"리셋 시간 정보 없음": "reset time unavailable", "리셋됨 · 새로고침 중": "reset · refreshing",
	"데이터 없음": "no data", "%s 확인": "checked %s", "%s 입력": "entered %s", "확인 전": "not checked yet", "방금": "just now", "%d분 전": "%dm ago", "오래전": "a while ago",

	// warnings
	"한도 소진 · %s": "Limit reached · %s", "소진 · %s 리셋": "limit reached · resets %s", "%.0f%% 사용 · %s": "%.0f%% used · %s", "%.0f%% · %s 리셋": "%.0f%% · resets %s",
	"현재 속도면 %s쯤 소진 예상": "At this pace, runs out around %s", "%s 소진 예상": "runs out %s",
	"%s 한도 끝.. 리셋은 %s": "%s limit is gone.. resets %s", "%s 한도 거의 다 썼어! 리셋은 %s": "%s limit is almost gone! Resets %s",
	"이 추세라면 %s 한도가 간당간당해.. %s쯤 바닥나": "At this rate the %s limit is cutting it close.. gone by %s", "%s 한도 %.0f%% 썼어. 아껴 쓰자": "%s limit is %.0f%% used. Easy now",
	"%s 한도 %.0f%% 남았는데 %s 리셋이야. 펑펑 써!": "%s limit has %.0f%% left and resets %s. Go wild!", "이 추세라면 %s 한도는 리셋까지 넉넉해": "At this rate the %s limit lasts until the reset",
	// what a subscription is
	"새 Cursor(Grok Build) 요금제와 한도를 공유합니다": "Shared with new Cursor (Grok Build) plans",
	"기존 Cursor 요금제용 · 새 요금제는 Grok 한도 공유":  "For legacy Cursor plans · new ones share Grok's",
	"기타": "Other", "직접 추가": "Custom",
	// reading and connecting
	"불러오기 오류: %v": "failed to load: %v", "Claude Code 응답 없음": "Claude Code is not responding", "계정 변경": "Switch", "구독 한도 정보가 없는 계정입니다": "No plan limits on this account", "Claude 한도를 불러오지 못했습니다": "Could not load Claude limits",
	"응답 없음": "no response", "응답 크기 초과": "response too large", "Codex 응답 없음": "Codex is not responding", "Codex 한도 정보 없음": "No limits from Codex",
	"Antigravity CLI 업데이트 필요": "Antigravity CLI needs an update", "Antigravity CLI 응답 없음": "Antigravity CLI is not responding", "Gemini 한도 정보 없음": "No limits from Gemini",
	"Copilot CLI 실행 실패": "Copilot CLI failed to start", "Copilot CLI 응답 없음": "Copilot CLI is not responding", "한도가 없는 계정입니다": "No set limit on this account",
	"Grok 한도 정보 없음": "No limits from Grok", "Grok 응답 없음": "Grok is not responding", "창을 열 수 없습니다": "Could not open the window",
	"%s 연결": "Connect %s",
	"%s 한도를 불러오려면 공식 프로그램(%s)이 필요합니다.\n\n%s에서 다운로드해 설치한 뒤 브라우저에서 로그인합니다. 계속하시겠습니까?": "Showing %s limits requires the official program (%s).\n\nIt will be installed from %s, then you sign in with your browser. Continue?",
	"설치하지 않고 쓰려면 대시보드에서 '설치 없이 사용'을 선택하세요.":                                         "To use it without installing, choose 'No install' in the dashboard.",
	"설치 없이 사용": "No install", "자동 연결로 전환": "Connect instead", "설치 없이 사용량을 직접 입력합니다.": "Enter your usage, nothing to install.",
	"공식 프로그램을 설치하는 중입니다. 1~2분 정도 걸릴 수 있습니다.": "Installing the official program. This can take a minute or two.",
	"이 창에 표시된 코드를 브라우저에 입력하고 승인해 주세요.":       "Enter the code shown in this window in your browser and approve.", "열린 페이지에서 GitHub CLI를 설치한 뒤 다시 연결해 주세요.": "Install GitHub CLI from the page that opened, then connect again.",
	"GitHub CLI 응답 없음": "GitHub CLI is not responding", "비공개 레포 사용량 기준 · 공개 레포는 무료": "Private repositories only · public ones are free",
	"설치하지 못했습니다. 인터넷 연결을 확인한 뒤 토큰캣에서 '연결'을 다시 눌러 주세요.":                    "It could not be installed. Check your internet connection, then press Connect in TokenCat again.",
	"회사 PC나 백신 프로그램이 설치를 막았을 수도 있습니다.":                                    "A work PC or antivirus software may also have blocked it.",
	"로그인이 완료되지 않았습니다. 토큰캣에서 다시 시도해 주세요.":                                  "The sign-in was not completed. Try again in TokenCat.",
	"Enter 키를 누르면 이 창이 닫힙니다":                                              "Press Enter to close this window",
	"브라우저에서 로그인을 완료해 주세요.":                                                "Complete the sign-in in your browser.",
	"Antigravity가 열리면 Google 계정으로 로그인해 주세요. 로그인 후 입력창이 나타나면 이 창을 닫아 주세요.": "When Antigravity opens, sign in with Google. Close this window once you are signed in.",
	"완료되었습니다. 이 창을 닫아도 됩니다.":                                              "Done. You can close this window.",
	"연결되지 않음": "Not connected", "연결": "Connect", "로그인이 필요합니다": "Sign-in required", "로그인": "Sign in",
	"브라우저에서 로그인을 완료해 주세요": "Complete the sign-in in your browser", "다시 시도": "Retry", "불러오는 중…": "Loading…",
	// signs
	"새로고침": "Refresh", "작업 표시줄에 고정": "Pin to taskbar", "맨 앞에 고정": "Always on top", "맨 앞 고정 해제": "Turn off always on top", "메뉴 막대에 고정": "Pin to menu bar", "앱을 응용 프로그램 폴더로 옮긴 뒤 다시 시도해 주세요.": "Move the app to the Applications folder and try again.", "창으로 분리": "Detach", "사용량 페이지 열기": "Open usage page", "붙여넣기": "Paste",
	"이름 바꾸기": "Rename", "새 버전 %s": "New version %s", "사용량 설정": "Set usage", "리셋 날짜 설정": "Set reset date",
	"트레이로 최소화": "Minimize to tray", "창 닫기": "Close window", "설정": "Settings", "항목 추가": "Add", "계정 정보 표시": "Show account", "계정 정보 숨기기": "Hide account", "CPU·RAM 숨기기": "Hide CPU·RAM", "CPU·RAM 표시": "Show CPU·RAM", "너비 초기화": "Reset width",
	// the open card
	"시스템": "System", "사용 중인 서비스를 연결해 주세요.": "Connect the services you use.", "직접 입력": "manual entry",
	"클릭하여 리셋 날짜 설정": "Click to set the reset date", "자동 조회를 지원하지 않는 서비스입니다.": "This service can't be read automatically.",
	"사용량 페이지에서 전체 복사(Ctrl+A, Ctrl+C) 후": "Copy the whole usage page (Ctrl+A, Ctrl+C),",
	"붙여넣기 버튼을 누르거나 막대를 클릭해 설정하세요.":      "then press Paste, or click the bar to set it.",
	"이름을 설정하고 사용량 텍스트를 복사한 후":           "Name it, copy its usage text,", "전체": "total",
	// versions
	"버전 기록": "Version history", "변경 사항 없음": "No release notes", "현재 버전": "Current", "이 버전으로 복원": "Restore this version", "업데이트": "Update",
	"적용 중…": "Applying…", "이전": "Previous", "다음": "Next", "확인 중…": "checking…", "배포된 버전 없음": "no releases yet",
	"Microsoft Store에서 업데이트": "updated by Microsoft Store", "다운로드 중…": "downloading…", "실행 실패 · 이전 버전으로 복원됨": "failed to start · restored",
	"이전 버전으로 복원되었습니다": "Restored the previous version", "선택한 버전을 실행할 수 없습니다": "The selected version failed to start", "버전 변경이 완료되었습니다": "Version changed",
	"GitHub 주소가 아닙니다": "not a GitHub address", "GitHub에 연결할 수 없습니다": "can't reach GitHub", "요청 한도 초과 · 잠시 후 다시 시도": "rate limited · try again later",
	"GitHub 오류 (%d)": "GitHub error (%d)", "다운로드가 중단되었습니다": "download interrupted", "파일 크기 초과": "file too large", "파일을 만들 수 없습니다": "can't create the file",
	"파일 검증에 실패했습니다": "file verification failed", "파일을 저장할 수 없습니다": "can't save the file", "폴더 쓰기 권한이 없습니다": "no write access to this folder",
	"설치 진행 중 · 잠시 후 다시 시도": "install in progress · try again later",
	"새 버전을 적용할 수 없습니다":     "can't apply the new version", "GitHub 응답 오류": "unexpected GitHub response",
	// numbers by hand
	"클립보드에서 사용량을 찾을 수 없습니다.\n\n사용량 페이지에서 전체 복사(Ctrl+A, Ctrl+C) 후 다시 시도해 주세요.\n막대를 클릭해 직접 설정할 수도 있습니다.": "No usage found in the clipboard.\n\nCopy the whole usage page (Ctrl+A, Ctrl+C) and try again.\nYou can also click the bar to set it manually.",
	"매주": "Weekly", "매월": "Monthly", "매월 %d일": "Day %d", "5시간마다 (지금부터)": "Every 5 hours (from now)", "설정 안 함": "None",
	"저장": "Save", "이름 (최대 7자 표시)": "Name (up to 7 characters shown)", "사용량 페이지 URL (선택)": "Usage page URL (optional)",
	// drawings
	"캐릭터 추가": "Add character", "AI에게 보낼 수정 요청을 복사할까요?": "Copy a fix request to send to your AI?",
	"방금 만든 픽셀 아트에 오류가 있어. %s\n같은 형식으로 수정해서 PET 1부터 끝까지 코드 블록 하나로 다시 보내 줘.": "There is an error in your pixel art. %s\nPlease fix it in the same format and send it again as one code block, from PET 1 to the end.",
	"내 캐릭터": "My character", "파일을 저장할 수 없습니다.": "The file could not be saved.", "‘%s’ 추가 완료": "‘%s’ added", "캐릭터를 클릭해 변경하거나 숨길 수 있습니다": "Click it to change or hide it",
	"말풍선 표시": "Show speech bubbles", "대사 추가": "Add lines",
	"# 캐릭터가 할 말을 한 줄에 하나씩 입력하고 저장하세요. 바로 적용됩니다.\n# 상황별 대사: [reset] 리셋 후, [low] 80% 이상, [out] 한도 소진, [night] 새벽\n\n[any]\n": "# Type what your character should say, one line each, and save. It applies right away.\n# For certain moments: [reset] after a reset, [low] from 80% used, [out] at the limit, [night] after midnight\n\n[any]\n",
	"고양이": "Cat", "숨기기": "Hide", "AI 프롬프트 복사": "Copy AI prompt", "클립보드에서 추가": "Add from clipboard",
	"캐릭터 폴더 열기": "Open characters folder", "프롬프트를 복사했습니다": "Prompt copied", "ChatGPT나 Claude에 붙여넣고 원하는 캐릭터를 입력하세요": "Paste it into ChatGPT or Claude and describe your character",
	"‘%s’의 색상 값이 올바르지 않습니다: %s": "Invalid color for ‘%s’: %s", "캐릭터 데이터를 찾을 수 없습니다. PET 1부터 전체를 복사했는지 확인해 주세요.": "No character data found. Make sure you copied everything from PET 1.",
	"지원하지 않는 크기입니다: %dx%d (가로·세로 4~%d)": "Unsupported size: %dx%d (4 to %d per side)", "색상 정보가 없습니다. 예: K = #2A2320": "No colors defined. Example: K = #2A2320",
	"프레임이 %d개입니다. 최대 40개까지 지원합니다.": "%d frames found. Up to 40 are supported.", "프레임 %d: %d줄입니다. %d줄이어야 합니다.": "Frame %d has %d lines. Expected %d.",
	"프레임 %d, %d번째 줄: 정의되지 않은 색상 문자가 있습니다: %s": "Frame %d, line %d has an undefined color letter: %s", "프레임 %d, %d번째 줄: %d칸입니다. %d칸이어야 합니다.": "Frame %d, line %d has %d characters. Expected %d.",
	// messages
	"창을 닫았습니다": "Window closed", "대시보드의 분리 버튼으로 다시 열 수 있습니다": "Open it again with the detach button in the dashboard", "확인": "OK", "취소": "Cancel",
	"트레이로 최소화했습니다": "Minimized to tray", "트레이 아이콘을 클릭하면 다시 표시됩니다": "Click the tray icon to show it again", "마우스를 올리면 불투명하게 표시됩니다": "Turns opaque on hover",
	"모든 모니터에서 위젯을 숨겼습니다.\n트레이 아이콘을 클릭하면 다시 표시됩니다.": "The widget is hidden on all monitors.\nClick the tray icon to show it again.", "위젯이 숨겨져 있습니다": "The widget is hidden", "이동할 빈 공간이 없습니다.": "No free space in that direction.",
	"임시 폴더에서는 자동 실행을 설정할 수 없습니다.\n파일을 다른 폴더로 옮긴 뒤 다시 실행해 주세요.": "Auto-start can't be set from a temporary folder.\nMove the file to another folder and run it again.",
	"자동 실행을 설정할 수 없습니다. 회사 PC는 관리자 정책으로 제한될 수 있습니다.":           "Auto-start could not be set. A work PC may restrict it by policy.",
	"오류가 발생해 종료되었습니다.\n%v": "TokenCat closed because of an error.\n%v", "창을 만들 수 없습니다.": "The window could not be created.",
	"설치된 앱 등록 실패 %d": "failed to register in Installed apps %d", "시작 메뉴 등록 실패": "failed to add to Start menu", "시작 메뉴 등록 실패 %x": "failed to add to Start menu %x", "다른 설치가 진행 중": "another installation is in progress",
	"CPU·RAM을 숨겼습니다": "CPU·RAM hidden", "+ 버튼을 눌러 다시 표시할 수 있습니다": "Press + to show it again", "직접 추가…": "Custom…",
	// the menu
	"소식": "News", "소문": "Rumor", "새 소식이 없습니다": "No news right now", "소식 알림": "News alerts",
	"대시보드 열기": "Open dashboard", "계정 연결": "Connect accounts", "모니터별 표시": "Monitors", "모든 모니터에 작업 표시줄 표시 (Windows 설정)": "Show taskbar on all monitors (Windows settings)",
	"표시 항목": "Visible items", "레이아웃": "Layout", "크기": "Size", "%s 연결하기": "Connect %s", "%s 사용량 입력": "Enter %s usage", "%s · 연결됨 (계정 변경)": "%s · connected (switch account)", "%s 로그인": "Sign in to %s",
	"창 모드": "Window", "플로팅 바 (세로)": "Floating bar (vertical)", "플로팅 바 (가로)": "Floating bar (horizontal)",
	"위로 이동": "Move up", "아래로 이동": "Move down", "왼쪽으로 이동": "Move left", "오른쪽으로 이동": "Move right",
	"현재 위치에 고정": "Lock position", "자동 배치": "Auto-arrange",
	"보기 방식": "View", "자동": "Automatic", "링 + CPU·GPU·RAM": "Rings + CPU·GPU·RAM", "링": "Rings", "목록": "List", "숫자": "Numbers",
	"라이트/다크 모드 전환": "Switch light/dark mode", "투명도": "Transparency", "위젯 숨기기": "Hide widget", "캐릭터": "Character", "버전 %s": "Version %s", "업데이트 가능 (%s)": "Update available (%s)",
	"업데이트 알림": "Update notifications", "언어 · Language": "언어 · Language", "시스템 기본값": "System default", "한국어": "한국어",
	"Windows 시작 시 자동 실행": "Launch at Windows startup", "로그인 시 자동 실행": "Launch at login", "로그 폴더 열기": "Open log folder", "종료": "Quit",
}
