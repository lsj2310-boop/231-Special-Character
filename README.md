# 231 특수문자 V1.1

**Made by LEE SAGN IL**

Windows 10/11 (64비트 x64)용 특수문자 자동 복사 프로그램입니다. 설치, 별도 런타임 및 인터넷 연결이 필요하지 않습니다.

## 주요 기능
- 기호문자, 그리스·러시아문자, 원·괄호문자, 선·단위문자를 한 화면에 표시
- 왼쪽 클릭으로 클립보드 자동 복사 및 복사 완료 안내
- 작업표시줄 및 알림 영역에서 다시 열기
- 중복 실행 방지, DPI 대응, 종료 버튼

## 다운로드
[Releases](https://github.com/lsj2310-boop/231-Special-Character/releases)에서 배포 파일이 등록되면 EXE 또는 ZIP을 다운로드할 수 있습니다.

## 사용 방법
1. EXE를 실행합니다.
2. 원하는 문자를 클릭하고 문서에서 Ctrl+V를 누릅니다.
3. X 또는 Esc 키로 최소화하고 작업표시줄 아이콘을 클릭하여 다시 엽니다.
4. 우측 하단 종료 버튼으로 완전히 종료합니다.
5. 작업표시줄 아이콘 우클릭 → 작업 표시줄에 고정.

## 참고
실행 파일은 코드 서명되지 않았습니다. Windows SmartScreen 경고가 표시될 수 있습니다. Linux에서 Windows x64 GUI 실행 파일로 교차 빌드했으며 실제 Windows 실행 검증은 하지 못했습니다.

## 소스 빌드
Go 1.23 이상에서 source 폴더로 이동 후 `go build -trimpath -ldflags="-s -w -H windowsgui" -o 231_special_character.exe .` 를 실행합니다. 원본 배포 ZIP의 `resource_windows_amd64.syso`는 아이콘 및 버전 리소스 포함 빌드에 필요합니다.

## 추가 제공 실행 파일
- 파일명: `231 특수문자.exe` (사용자 제공 별도 실행 파일, 23,040 bytes)
- 형식: Windows PE32 / .NET
- SHA-256: `22d53f11d887ebe426634949c4b887f9f86fce0ed43fd2c68663176f1ca3d1de`
- 기존 v1.1 EXE와 별도 파일입니다. 실제 실행 및 기능 동일성은 검증하지 않았습니다.
- Releases 첨부 예정 파일이며, 실제 다운로드 가능 여부는 Releases에서 확인하세요.
