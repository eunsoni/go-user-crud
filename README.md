# go-crud-app
간단한 Go + MongoDB CRUD 예제 (mgm 사용)

## 요약
- MongoDB 드라이버 + mgm(ODM)으로 모델/핸들러를 mgm 방식으로 전면 전환했습니다.
- ID는 MongoDB ObjectID(_id, hex string) 사용.
- 기본 DB 이름: `go_crud` (환경변수로 변경 가능).

## MongoDB의 스키마리스 특성

MongoDB는 관계형 데이터베이스와 달리 **스키마리스(Schemaless)** 또는 **유연한 스키마(Flexible Schema)** 구조를 가지고 있어, 필드(컬럼) 추가나 변경이 매우 유연합니다.

### MongoDB vs 관계형 DB 비교

#### 관계형 DB (MySQL/PostgreSQL)
- **엄격한 스키마 (Strict Schema)**
- 테이블 구조 변경 시 `ALTER TABLE` 필수
- 컬럼 추가/삭제 시 마이그레이션 스크립트 필요
- 배포 시 DB 스키마 버전 관리 필요

#### MongoDB
- **스키마리스 (Schemaless) / 유연한 스키마 (Flexible Schema)**
- 문서마다 다른 필드를 가질 수 있음
- 코드에서 구조체만 수정하면 됨
- DB 마이그레이션 스크립트 불필요
- **테이블(컬렉션)에 직접 접속해서 필드를 추가할 필요가 전혀 없음**

### 실무 예시

새로운 필드 추가 시:
1. Go 코드의 구조체에 필드 추가
2. 코드 배포
3. 끝! (별도의 DB 마이그레이션 불필요)

```go
// 기존
type User struct {
    mgm.DefaultModel `bson:",inline"`
    Name  string `json:"name" bson:"name"`
    Email string `json:"email" bson:"email"`
    Age   int    `json:"age" bson:"age"`
}

// 새 필드 추가 - 코드만 수정하면 됨!
type User struct {
    mgm.DefaultModel `bson:",inline"`
    Name     string `json:"name" bson:"name"`
    Email    string `json:"email" bson:"email"`
    Age      int    `json:"age" bson:"age"`
    Phone    string `json:"phone,omitempty" bson:"phone,omitempty"` // 새 필드
    Address  string `json:"address,omitempty" bson:"address,omitempty"` // 새 필드
}
```

## Prerequisites
- Go (>=1.20 권장)
- Docker (로컬 Mongo 실행 권장)
- jq (옵션, curl 응답에서 id 추출 시 편리)

## 설정 (환경변수)
- 기본값 사용 시 별도 설정 불필요.
- 커스텀 설정:
```bash
export MONGO_URI="mongodb://user:pass@host:27017"
export MONGO_DB="go_crud"
```

## 의존성 설치
```bash
go mod tidy
```

## 실행
- 로컬 Mongo(Docker) 실행 예:
```bash
docker run -d --name mongo -p 27017:27017 mongo:6.0
```
- 서버 실행:
```bash
go run ./cmd/main.go
```

## 빌드
```bash
go build ./...
```

## API (요약)
- POST /users
  - Request JSON: {"name":"홍길동","email":"hong@test.com","age":28}
  - Response: { "id":"<ObjectID hex>", "name":..., "email":..., "age":... } (201)
- GET /users
  - 모든 사용자 리스트 (id는 hex string)
- GET /users/{id}
  - id는 24자리 ObjectID hex
- PUT /users/{id}
  - 부분 업데이트 허용. body에 변경할 필드만 포함.
- DELETE /users/{id}
  - 삭제(204 No Content)

## 간단한 curl 예제
```bash
# 생성
curl -i -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"홍길동","email":"hong@test.com","age":28}'

# id 추출 (jq 필요)
id=$(curl -s -X POST http://localhost:8080/users -H "Content-Type: application/json" -d '{"name":"A","email":"a@e","age":20}' | jq -r '.id')

# 조회
curl -i http://localhost:8080/users/$id

# 전체 조회
curl -i http://localhost:8080/users

# 수정(부분)
curl -i -X PUT "http://localhost:8080/users/$id" -H "Content-Type: application/json" -d '{"name":"변경"}'

# 삭제
curl -i -X DELETE "http://localhost:8080/users/$id"
```

## DB 관리/권장
- email unique 인덱스 추천:
```js
db.getSiblingDB("go_crud").users.createIndex({email:1}, {unique:true})
```
- 기존 정수 id(이전 데이터)가 있으면 마이그레이션 필요.

## 테스트 / 유틸
- 코드 포맷/검사:
```bash
gofmt -w .
go vet ./...
go test ./...
```

## mgm 관련(간단)
- 모델은 `mgm.DefaultModel` 임베드 (자동 _id/타임스탬프)
- mgm 초기화: `internal/database/connector.go`에서 `mgm.SetDefaultConfig`로 설정됨
- 핸들러는 `mgm.Coll(model).Create(model)` 또는 mgm이 제공하는 컬렉션을 사용하도록 정리되어 있음

## 문제 발생 시
- 서버 로그 확인(서버 실행 터미널)
- Mongo 접속 확인:
```bash
docker exec -it mongo mongosh --eval 'db.getSiblingDB("go_crud").users.find().toArray()'
```
