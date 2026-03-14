# AGENTS.md

이 저장소에서 작업하는 Codex 세션은 아래 규칙을 우선합니다.

## 기본 원칙

- 먼저 현재 코드와 실행 흐름을 확인하고 추측하지 않습니다.
- 요청 범위를 벗어난 리팩터링은 하지 않습니다.
- 변경은 가능한 한 작고 직접적으로 만듭니다.
- 수정 후에는 가능한 범위에서 테스트, 실행, 검증을 먼저 시도합니다.

## 빌드 / 실행 / 테스트

- 기본 실행: `go run ./cmd/server`
- 샘플 데이터만 주입: `go run ./cmd/server -seed-only`
- 전체 테스트: `go test ./...`
- Makefile 사용 가능: `make run`, `make test`, `make seed`

기본 환경 변수:

- `SHORTLINK_ADDR=:8080`
- `SHORTLINK_BASE_URL=http://localhost:8080`
- `SHORTLINK_DB_PATH=data/shortlink.db`

## 구조 규칙

- HTTP 진입점은 `cmd/server/main.go` 입니다.
- 라우팅과 응답 로직은 `internal/app/`에 둡니다.
- URL 검증과 단축 코드 생성 로직은 `internal/service/`에 둡니다.
- SQLite 접근, 마이그레이션, 시드는 `internal/store/`에 둡니다.
- HTML 템플릿과 CSS는 `web/`에 둡니다.
- SQL 스키마 변경은 `migrations/*.sql`에 추가합니다.

## 구현 가정

- URL은 `http` 또는 `https`만 허용합니다.
- 커스텀 별칭은 소문자로 정규화하며 `4-32`자의 `a-z`, `0-9`, `-`, `_`만 허용합니다.
- 예약어 `api`, `links`, `r`, `static`은 별칭으로 사용할 수 없습니다.
- 데이터베이스가 비어 있으면 서버 시작 시 샘플 데이터가 자동 시드됩니다.
- 리다이렉트는 `302 Found`를 사용합니다.

## 후속 작업 시 주의점

- 통계 쿼리나 목록 쿼리를 바꿀 때는 정렬 기준과 limit를 유지하는지 확인합니다.
- HTML 라우트를 바꾸면 404 동작과 stats 페이지 링크도 함께 점검합니다.
- API 응답 구조를 바꾸면 README의 curl 예시도 함께 업데이트합니다.
- SQLite 에러 처리를 바꾸면 중복 별칭 메시지가 유지되는지 확인합니다.
