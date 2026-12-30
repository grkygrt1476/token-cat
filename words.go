package main

import (
	"regexp"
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
	"주 모니터": "main monitor", "왼쪽 모니터": "left monitor", "오른쪽 모니터": "right monitor", "위쪽 모니터": "upper monitor", "아래쪽 모니터": "lower monitor",
	// rings and the small window
	"눌러서 연결": "click to connect", "눌러서 로그인": "click to sign in", "로그인 중": "signing in", "못 읽음": "not readable", "눌러서 넣기": "click to enter",
	"%s 리셋": "resets %s", "직접 넣음": "entered by you", "새로 읽는 중": "reading again", "읽는 중": "reading", "아직 읽은 기록이 없습니다": "Nothing read yet",
	"%s 리셋 · %s": "resets %s · %s", "비침 %d%%": "%d%% see-through",
	// times
	"일요일": "Sun", "월요일": "Mon", "화요일": "Tue", "수요일": "Wed", "목요일": "Thu", "금요일": "Fri", "토요일": "Sat",
	"곧": "soon", "%d분 뒤": "in %dm", "%d시간 뒤": "in %dh", "%d일 뒤": "in %dd",
	"리셋 시각 모름": "reset time unknown", "리셋됨 · 새로 읽는 중": "reset · reading again",
	"아직 읽지 못함": "not read yet", "방금 읽음": "just now", "%d분 전 읽음": "%dm ago", "%d시간 전 읽음": "%dh ago", "%d일 전 읽음": "%dd ago",
	"방금 넣음": "entered just now", "%d분 전 넣음": "entered %dm ago", "%d시간 전 넣음": "entered %dh ago", "%d일 전 넣음": "entered %dd ago",
	// warnings
	"다 썼습니다 · %s": "used up · %s", "다 씀 · %s 리셋": "used up · resets %s", "%.0f%% 썼습니다 · %s": "%.0f%% used · %s", "%.0f%% · %s 리셋": "%.0f%% · resets %s",
	"이 속도면 %s쯤 다 씁니다": "at this pace it runs out around %s", "%s 소진": "runs out %s", "%s쯤 소진": "runs out ~%s",
	// what a subscription is
	"새 Cursor(Grok Build) 요금제도 이 한도를 같이 씁니다": "New Cursor (Grok Build) plans share this limit",
	"예전 Cursor 요금제용 · 새 요금제는 Grok과 한 통":      "For legacy Cursor plans · new ones share Grok's",
	"직접": "Mine", "직접 추가": "Custom",
	// reading and connecting
	"읽다가 멈춤: %v": "stopped while reading: %v", "Claude Code가 답하지 않습니다": "Claude Code does not answer", "구독 한도가 나오지 않는 계정입니다": "This account shows no plan limits",
	"답이 없습니다": "no answer", "답이 너무 깁니다": "the answer is too long", "Codex가 답하지 않습니다": "Codex does not answer", "Codex가 한도를 알려주지 않습니다": "Codex gives no limits",
	"Antigravity CLI를 새 버전으로 올려 주세요": "Please update Antigravity CLI", "Antigravity CLI가 답하지 않습니다": "Antigravity CLI does not answer", "Gemini 한도를 찾지 못했습니다": "No Gemini limits found",
	"Copilot CLI가 켜지지 않습니다": "Copilot CLI does not start", "Copilot CLI가 답하지 않습니다": "Copilot CLI does not answer", "정해진 한도가 없는 계정입니다": "This account has no set limit",
	"Grok이 한도를 알려주지 않습니다": "Grok gives no limits", "Grok이 답하지 않습니다": "Grok does not answer", "창을 열지 못했습니다": "The window could not be opened",
	"%s 연결": "Connect %s",
	"한도를 읽으려면 %s 공식 프로그램(%s)이 필요합니다.\n\n%s에서 받아 설치하고, 이어서 브라우저에 로그인 창을 엽니다. 계속할까요?": "To read the limits of %s, its official program (%s) is needed.\n\nIt will be installed from %s, and then a sign-in page opens in your browser. Continue?",
	"1. 공식 프로그램을 설치합니다. 1~2분 걸릴 수 있습니다.":                                            "1. Installing the official program. This can take a minute or two.",
	"브라우저에 로그인 창이 열립니다. 로그인을 마치고 돌아오세요.":                                            "A sign-in page opens in your browser. Come back here when you are done.",
	"곧 Antigravity가 열리고 Google 로그인을 묻습니다. 로그인이 끝나 입력칸이 보이면 이 창을 닫으세요.":              "Antigravity opens next and asks you to sign in with Google. Close this window once you are signed in.",
	"끝났습니다. 이 창은 닫아도 됩니다.":                                                          "Done. You can close this window.",
	"아직 연결되지 않았습니다": "Not connected yet", "연결": "Connect", "로그인이 필요합니다": "Please sign in", "로그인": "Sign in",
	"열린 창과 브라우저에서 로그인하세요": "Sign in with the open window", "다시": "Again", "읽는 중입니다": "Reading…",
	// signs
	"새로고침": "Refresh", "작업 표시줄에 붙이기": "Put in the taskbar", "떼어내기": "Take off", "사용량 페이지 열기": "Open the usage page", "복사한 내용 넣기": "Paste what I copied",
	"이름 바꾸기": "Rename", "새 버전 %s": "Version %s is out", "눌러서 맞추기": "Click to set", "리셋 날짜 정하기": "Set the reset day",
	"넣어두기": "Put away", "메뉴": "Menu", "CPU·RAM 숨기기": "Hide CPU and RAM", "CPU·RAM 보이기": "Show CPU and RAM", "너비 원래대로": "Normal width",
	// the open card
	"이 컴퓨터": "This computer", "쓰는 서비스의 ‘연결’을 누르면 로그인 창이 열립니다.": "Press Connect on the ones you use to sign in.", "직접 넣는 곳": "entered by you",
	"눌러서 리셋 날짜 정하기": "click to set the reset day", "공식으로 읽는 방법이 없어 직접 넣습니다.": "There is no official way to read this one.",
	"지구본으로 페이지를 열고, 전체 복사(Ctrl+A, C)한 다음": "Open its page (globe), copy all (Ctrl+A, C),",
	"클립보드 아이콘을 누르세요. 막대를 눌러 맞춰도 됩니다.":     "then press the clipboard. Or click the bar.",
	"연필로 이름을 정하고, 사용량을 복사한 다음":            "Name it (pencil), copy its usage text,", "전체": "total",
	// versions
	"버전": "Versions", "적어 둔 내용이 없습니다": "No notes", "지금 쓰는 버전": "in use", "이 버전으로 되돌리기": "Go back to this version", "이 버전으로 업데이트": "Update to this version",
	"바꾸는 중": "Changing…", "위로": "Up", "아래로": "Down", "확인하는 중": "checking", "방금 확인함": "checked just now", "아직 올라온 버전이 없습니다": "nothing published yet",
	"업데이트는 스토어가 합니다": "the Store updates it", "받는 중": "downloading", "켜지지 않아 되돌렸습니다": "it did not start; went back",
	"원래 버전으로 돌아왔습니다": "Back to the version before", "고른 버전이 켜지지 않았습니다": "The chosen version did not start", "버전을 바꿨습니다": "The version was changed",
	"깃허브 주소가 아닙니다": "not a GitHub address", "깃허브에 연결하지 못했습니다": "GitHub cannot be reached", "깃허브가 잠시 쉬라고 합니다. 나중에 다시 해 주세요": "GitHub asks to wait; try later",
	"깃허브가 %d로 답했습니다": "GitHub answered %d", "받다가 끊겼습니다": "the download broke off", "파일이 너무 큽니다": "the file is too large", "파일을 만들지 못했습니다": "the file could not be made",
	"받은 파일이 깃허브의 것과 다릅니다": "the file is not GitHub's", "파일을 저장하지 못했습니다": "the file could not be saved", "이 폴더에서는 파일을 바꿀 수 없습니다": "this folder cannot be changed",
	"설치가 진행 중입니다. 잠시 뒤에 다시 해 주세요": "it is being installed; try again shortly",
	"새 파일을 놓지 못했습니다":              "the new file did not fit in", "깃허브의 답을 읽지 못했습니다": "GitHub's answer is unclear",
	// numbers by hand
	"복사한 글에서 사용량을 찾지 못했습니다.\n\n사용량 페이지에서 Ctrl+A, Ctrl+C로 전체를 복사한 다음 다시 눌러 주세요.\n그래도 안 되면 막대를 눌러 직접 맞출 수 있습니다.": "No usage was found in what you copied.\n\nOn the usage page press Ctrl+A and Ctrl+C to copy everything, then try again.\nYou can also click the bar to set it yourself.",
	"매주": "Every week", "매달": "Every month", "매달 %d일": "Day %d", "5시간마다 (지금부터)": "Every 5 hours (from now)", "정하지 않음": "Not set",
	"저장": "Save", "이름 (링에는 7글자까지 보입니다)": "Name (the ring shows 7 letters)", "사용량 페이지 주소 (없으면 비워 두세요)": "Address of its usage page (may stay empty)",
	// drawings
	"그림 넣기": "Add a drawing", "GPT나 Claude에게 고쳐 달라고 할 말을 복사할까요?": "Copy a message that asks GPT or Claude to fix it?",
	"네가 만든 도트 그림에 문제가 있어. %s\n같은 형식으로 고쳐서, PET 1부터 끝까지 코드 블록 하나로 다시 보내 줘.": "There is a problem with your pixel art. %s\nPlease fix it in the same format and send it again as one code block, from PET 1 to the end.",
	"내 그림": "My drawing", "파일을 저장하지 못했습니다.": "The file could not be saved.", "‘%s’ 넣었습니다": "Added ‘%s’", "그림을 누르면 바꾸거나 끌 수 있습니다": "Click it to change it or turn it off",
	"고양이": "Cat", "끄기": "Off", "① GPT·Claude에게 줄 지시문 복사": "1. Copy the instructions for GPT or Claude", "② 받은 그림 넣기 (복사한 다음 누르기)": "2. Add the drawing I copied",
	"그림 폴더 열기": "Open the drawings folder", "지시문을 복사했습니다": "Instructions copied", "GPT나 Claude에 붙여넣고 원하는 그림을 적으세요": "Paste them into GPT or Claude and say what you want",
	"‘%s’의 색을 읽지 못했습니다: %s": "The color of ‘%s’ cannot be read: %s", "그림이 없습니다. PET 1로 시작하는 글 전체를 복사했는지 확인해 주세요.": "There is no picture. Please copy the whole text that starts with PET 1.",
	"크기가 %dx%d입니다. 가로와 세로는 4에서 %d 사이여야 합니다.": "The size is %dx%d. Width and height must be from 4 to %d.", "색이 하나도 없습니다. ‘K = #2A2320’ 같은 줄이 필요합니다.": "There are no colors. Lines such as ‘K = #2A2320’ are needed.",
	"그림이 %d개입니다. 40개까지 넣을 수 있습니다.": "There are %d pictures. At most 40 are allowed.", "%d번째 그림이 %d줄입니다. %d줄이어야 합니다.": "Picture %d has %d lines. It must have %d.",
	"%d번째 그림 %d번째 줄에 색을 정하지 않은 글자가 있습니다: %s": "Picture %d, line %d has a letter without a color: %s", "%d번째 그림 %d번째 줄이 %d칸입니다. %d칸이어야 합니다.": "Picture %d, line %d has %d letters. It must have %d.",
	// messages
	"위젯을 넣어뒀습니다": "Put away", "시계 옆 아이콘을 누르면 다시 나옵니다": "Click the icon by the clock to bring it back", "마우스를 올리면 또렷해집니다": "It turns solid under the pointer",
	"모든 작업 표시줄에서 껐습니다.\n시계 옆 트레이 아이콘을 오른쪽 클릭하면 다시 켤 수 있습니다.": "It is off on every taskbar.\nRight-click the icon by the clock to turn it on again.", "그쪽에는 빈칸이 없습니다.": "There is no free space on that side.",
	"지금은 임시 폴더에서 열려 있습니다. 이 파일을 문서나 바탕화면 같은 폴더로 옮기고, 거기서 다시 연 다음 켜 주세요.": "It is running from a temporary folder. Move the file to a folder such as Documents, open it there, and turn this on again.",
	"등록하지 못했습니다. 회사 컴퓨터라면 관리 정책으로 막혀 있을 수 있습니다.":                         "This could not be set. On a work computer a policy may not allow it.",
	"문제가 생겨 멈췄습니다.\n%v": "It stopped because of a problem.\n%v", "창을 만들지 못했습니다.": "The window could not be made.",
	"앱 목록에 넣지 못함 %d": "not added to the list of apps %d", "시작 메뉴에 넣지 못함": "not added to the Start menu", "시작 메뉴에 넣지 못함 %x": "not added to the Start menu %x", "다른 설치가 끝나지 않음": "another installation is not finished",
	// the menu
	"전체 보기": "Show everything", "계정 연결": "Connect accounts", "작업 표시줄별 켜기/끄기": "On or off for each taskbar", "다른 모니터에도 작업 표시줄 보이기 (윈도우 설정)": "Show the taskbar on other monitors (Windows settings)",
	"여기에 보일 것 (%s)": "Shown here (%s)", "여기 위치": "Place", "%s 연결하기": "Connect %s", "%s 사용량 넣기": "Enter usage of %s", "%s · 연결됨 (다른 계정으로 로그인)": "%s · connected (sign in with another account)", "%s 로그인": "Sign in to %s",
	"떼어내서 작은 창으로": "Take off, as a small window", "떼어내서 세로 띠로": "Take off, as a tall strip", "떼어내서 가로 띠로": "Take off, as a wide strip",
	"위쪽 빈칸으로": "To the free space above", "아래쪽 빈칸으로": "To the free space below", "왼쪽 빈칸으로": "To the free space on the left", "오른쪽 빈칸으로": "To the free space on the right",
	"놓은 자리에 그대로 두기": "Stay where I put it", "빈칸에 알아서 맞추기": "Fit into free space by itself",
	"여기 모양": "Look", "알아서": "Automatic", "링 + CPU·GPU·RAM": "Rings + CPU, GPU, RAM", "링만": "Rings only", "글자 줄": "Lines", "숫자만": "Numbers only",
	"보통 크기": "Normal size", "크게": "Large", "아주 크게": "Very large", "밝게/어둡게 바꾸기": "Light or dark", "투명도": "See-through", "안 비침": "Off",
	"여기서 끄기 (%s)": "Turn off here (%s)", "도트 그림": "Pixel pet", "버전 %s": "Version %s", "새 버전 %s 보기": "See version %s", "버전 관리 (업데이트 · 되돌리기)": "Versions (update, go back)",
	"새 버전 알려주기": "Tell me about new versions", "언어 · Language": "언어 · Language", "윈도우 설정대로": "Same as Windows", "한국어": "한국어",
	"컴퓨터 켤 때 같이 켜기": "Start with Windows", "기록 폴더 열기": "Open the data folder", "끝내기": "Quit",
}
