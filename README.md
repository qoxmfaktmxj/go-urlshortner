# ShortLink

ShortLink는 로그인 없이 바로 써볼 수 있는 URL 단축 서비스입니다.  
긴 주소를 짧은 코드로 바꿔 주고, 누가 얼마나 눌렀는지까지 간단하게 확인할 수 있습니다.

홈 화면에서 링크를 만들고, 만들어진 짧은 주소로 접속하면 원래 주소로 이동합니다. 이동할 때마다 클릭 정보가 SQLite에 쌓이고, 통계 페이지에서 최근 클릭 기록을 바로 볼 수 있습니다.

## 어떤 앱인가

- 긴 URL을 짧은 링크로 바꿉니다.
- 원하는 별칭이 있으면 직접 지정할 수 있습니다.
- 최근에 만든 링크를 홈 화면에서 바로 볼 수 있습니다.
- 짧은 링크를 누를 때마다 클릭 수, referer, user-agent를 저장합니다.
- 링크별 통계 페이지와 JSON API를 함께 제공합니다.
- 인증 없이 바로 실행하고 확인할 수 있게 가장 단순한 흐름으로 만들었습니다.

## 사용한 기술

이 프로젝트는 일부러 복잡한 프레임워크를 쓰지 않았습니다. 구조를 따라가기 쉽고, Go 기본기 위주로 읽히는 쪽을 택했습니다.

- Go 1.26.1 toolchain
- `net/http`
  HTTP 서버와 라우팅은 표준 라이브러리만 사용했습니다.
- `html/template`
  서버 사이드 렌더링으로 홈 화면과 통계 화면을 만듭니다.
- `database/sql`
  저장소 계층을 직접 구현해서 쿼리 흐름이 드러나게 했습니다.
- SQLite
  별도 서버 없이 파일 하나로 바로 실행할 수 있어서 작은 프로젝트에 맞습니다.
- `modernc.org/sqlite`
  SQLite 드라이버입니다. 로컬에 SQLite를 따로 설치하지 않아도 됩니다.
- 최소한의 바닐라 CSS
  화면 확인에 필요한 수준만 넣고, 불필요한 프론트엔드 의존성은 두지 않았습니다.
- Docker
  로컬에 Go가 없어도 빌드와 테스트를 컨테이너에서 돌릴 수 있게 했습니다.

## 주요 기능

- `GET /`
  링크 생성 폼과 최근 생성 링크 목록을 보여줍니다.
- `POST /links`
  웹 폼으로 단축 링크를 생성합니다.
- `GET /r/{code}`
  원본 URL로 리다이렉트하고 클릭 이벤트를 기록합니다.
- `GET /links/{code}/stats`
  원본 주소, 짧은 주소, 생성 시각, 총 클릭 수, 최근 20개 클릭 기록을 보여줍니다.
- `POST /api/links`
  JSON으로 단축 링크를 생성합니다.
- `GET /api/links/{code}`
  링크 기본 정보를 조회합니다.
- `GET /api/links/{code}/stats`
  통계 정보를 JSON으로 조회합니다.
- 커스텀 404 페이지
- 샘플 데이터 자동 시드

## 화면 예시

### 홈 화면

긴 URL 입력, 커스텀 별칭 지정, 최근 생성 링크 목록 확인을 한 화면에서 처리할 수 있습니다.

![ShortLink 홈 화면](./docs/screenshots/home.png)

### 링크 통계 화면

샘플 링크 `welcome` 기준으로 원본 주소, 짧은 주소, 총 클릭 수, 최근 클릭 로그를 바로 확인할 수 있습니다.

![ShortLink 통계 화면](./docs/screenshots/stats.png)

## 실행 방법

기본 실행:

```bash
go run ./cmd/server
```

앱이 뜨면 브라우저에서 `http://localhost:8080`으로 접속하면 됩니다.

샘플 데이터만 넣고 끝내려면:

```bash
go run ./cmd/server -seed-only
```

기본 환경 변수는 아래와 같습니다.

- `SHORTLINK_ADDR=:8080`
- `SHORTLINK_BASE_URL=http://localhost:8080`
- `SHORTLINK_DB_PATH=data/shortlink.db`

PowerShell에서 포트를 바꿔 실행하는 예시:

```powershell
$env:SHORTLINK_BASE_URL="http://localhost:9090"
$env:SHORTLINK_ADDR=":9090"
go run ./cmd/server
```

## Makefile

자주 쓰는 명령은 Makefile로도 묶어 두었습니다.

```bash
make run
make test
make seed
```

## 테스트 방법

로컬에 Go가 설치되어 있다면 가장 간단한 방법은 아래입니다.

```bash
go test ./...
```

로컬에 Go가 없다면 Docker로도 테스트할 수 있습니다.

```powershell
docker run --rm -v "${PWD}:/src" -w /src golang:1.26.1-bookworm go test ./...
```

직접 동작을 확인할 때는 아래 순서로 보면 됩니다.

1. `go run ./cmd/server`로 서버를 띄웁니다.
2. 홈 화면에서 긴 URL을 넣고 링크를 하나 생성합니다.
3. 생성된 짧은 링크를 눌러 실제로 리다이렉트되는지 확인합니다.
4. 통계 페이지에서 클릭 수와 최근 클릭 로그가 늘어나는지 봅니다.
5. API 예시를 `curl`로 호출해 JSON 응답을 확인합니다.

## API 예시

### 링크 생성

```bash
curl -X POST http://localhost:8080/api/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/docs","alias":"team-docs"}'
```

응답 예시:

```json
{
  "code": "team-docs",
  "original_url": "https://example.com/docs",
  "short_url": "http://localhost:8080/r/team-docs",
  "created_at": "2026-03-14T12:00:00Z"
}
```

### 링크 기본 정보 조회

```bash
curl http://localhost:8080/api/links/team-docs
```

### 링크 통계 조회

```bash
curl http://localhost:8080/api/links/team-docs/stats
```

응답 예시:

```json
{
  "code": "team-docs",
  "original_url": "https://example.com/docs",
  "short_url": "http://localhost:8080/r/team-docs",
  "created_at": "2026-03-14T12:00:00Z",
  "total_clicks": 3,
  "recent_clicks": [
    {
      "clicked_at": "2026-03-14T12:10:00Z",
      "referer": "https://google.com/",
      "user_agent": "Mozilla/5.0"
    }
  ]
}
```

## Docker

이미지 빌드:

```bash
docker build -t shortlink .
```

컨테이너 실행:

```bash
docker run --rm -p 8080:8080 -v shortlink-data:/data shortlink
```

## 프로젝트 구조

```text
cmd/server/main.go          서버 시작점
internal/app/               라우팅, 핸들러, 템플릿 렌더링
internal/config/            환경 변수 설정
internal/model/             도메인 모델
internal/service/           URL 검증, 단축 코드 생성
internal/store/             SQLite 저장소, 마이그레이션, 시드
migrations/                 SQL 마이그레이션 파일
web/                        HTML 템플릿, 정적 CSS
Makefile                    자주 쓰는 실행 명령
Dockerfile                  컨테이너 빌드 설정
AGENTS.md                   다음 작업자를 위한 규칙
```

## 데이터 모델

- `links(id, code unique, original_url, created_at)`
- `clicks(id, link_id, referer, user_agent, clicked_at)`

## 동작 기준과 가정

- 긴 URL은 `http` 또는 `https`만 허용합니다.
- 커스텀 별칭은 소문자로 정규화합니다.
- 별칭은 4자 이상 32자 이하이며 `a-z`, `0-9`, `-`, `_`만 허용합니다.
- `api`, `links`, `r`, `static`은 예약어라서 별칭으로 쓸 수 없습니다.
- 리다이렉트는 `302 Found`를 사용합니다.
- 홈 화면에는 최근 생성 링크 10개를 보여줍니다.
- 통계 화면에는 최근 클릭 20개를 보여줍니다.
- 데이터베이스가 비어 있으면 첫 실행 때 샘플 링크와 샘플 클릭 데이터를 넣습니다.

## 왜 이렇게 만들었는가

이 프로젝트는 기능보다 구조를 읽기 쉽게 두는 쪽에 무게를 뒀습니다.

- 서버는 `cmd/server`에서 시작하고
- HTTP 처리는 `internal/app`
- 비즈니스 규칙은 `internal/service`
- DB 접근은 `internal/store`

이렇게 나눠 두면 규모가 조금 커져도 어디를 봐야 할지 바로 찾을 수 있습니다.  
ORM을 쓰지 않은 것도 같은 이유입니다. 쿼리와 저장 흐름을 그대로 볼 수 있어 수정할 때 덜 헷갈립니다.
