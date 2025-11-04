package database

import (
	"context" // 컨텍스트(타임아웃/취소) 생성용
	"fmt"     // 간단한 로그 출력용
	"os"      // 환경변수 읽기용
	"sync"    // 동시성 제어용 (sync.Once)
	"time"    // 시간/타임아웃 관련

	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/mongo"         // MongoDB 드라이버 핵심 타입
	"go.mongodb.org/mongo-driver/mongo/options" // MongoDB 연결 옵션 구성
)

// 전역 변수들
var (
	client *mongo.Client // MongoDB 클라이언트 인스턴스(포인터). Connect 성공 시 설정됨.
	once   sync.Once     // Connect 로직을 한 번만 실행하도록 보장하는 도구
)

// Connect MongoDB (환경변수 MONGO_URI, MONGO_DB 사용)
// 호출 시:
// - MONGO_URI 환경변수에서 URI를 읽음(없으면 로컬 기본값 사용)
// - context.WithTimeout로 10초 타임아웃을 적용하여 mongo.Connect와 Ping 수행
// - sync.Once로 프로그램 전체에서 실제 연결은 한 번만 시도됨
// 반환값:
// - 성공 시 nil, 실패 시 error
func Connect() error {
	var err error // once.Do 내부에서 설정될 수 있는 에러를 보관

	// once.Do에 전달한 함수는 프로그램 실행 중 최초 한 번만 실행됨
	once.Do(func() {
		// 환경변수에서 URI 읽기
		uri := os.Getenv("MONGO_URI")
		if uri == "" {
			// MONGO_URI가 없으면 로컬 기본값 사용
			uri = "mongodb://localhost:27017"
		}

		dbName := os.Getenv("MONGO_DB")
		if dbName == "" {
			dbName = "go_crud"
		}

		// 연결/핑에 사용할 컨텍스트 생성(10초 타임아웃)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel() // 함수 종료 시 컨텍스트 자원 해제

		// MongoDB에 연결 시도 (비동기 연결이지만 Ping으로 확인)
		client, err = mongo.Connect(ctx, options.Client().ApplyURI(uri))
		if err != nil {
			// 연결 시도 실패 -> err에 값이 들어가고 once.Do 블록 종료
			return
		}

		// 실제 연결이 유효한지 확인(ping)
		err = client.Ping(ctx, nil)
		if err != nil {
			// Ping 실패 -> err에 값이 들어가고 once.Do 블록 종료
			return
		}

		// 연결 성공 로그 출력 (개발용)
		fmt.Println("Connected to MongoDB:", uri)

		if mgmErr := mgm.SetDefaultConfig(nil, dbName, options.Client().ApplyURI(uri)); mgmErr != nil {
			err = mgmErr
			return
		}
		fmt.Println("mgm initialized with DB:", dbName)
	})
	// Connect 호출자에게 결과(err 또는 nil) 반환
	return err
}

// Disconnect MongoDB
// - client가 nil이면 아무 작업도 하지 않음
// - Disconnect 호출 시 5초 타임아웃을 적용하여 안전하게 종료
func Disconnect() error {
	// 아직 client가 생성되지 않았으면 종료할 것이 없음
	if client == nil {
		return nil
	}

	// Disconnect에도 타임아웃 적용(리소스 정리용)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 드라이버의 Disconnect 호출(연결 종료)
	return client.Disconnect(ctx)
}

// DB 반환 (환경변수 MONGO_DB or 기본값 go_crud)
// - 반환된 *mongo.Database에서 .Collection("users") 등으로 컬렉션 작업을 수행
// - 주의: Connect가 성공적으로 호출되어 client가 설정되어 있어야 안전함
func DB() *mongo.Database {
	// DB 이름을 환경변수에서 읽음
	dbName := os.Getenv("MONGO_DB")
	if dbName == "" {
		// 설정되어 있지 않다면 기본값 사용
		dbName = "go_crud"
	}
	// client.Database는 client가 nil이면 런타임 패닉 가능 -> Connect 성공 후 사용
	return client.Database(dbName)
}
