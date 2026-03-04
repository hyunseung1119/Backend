# 01. Go Fundamentals

> Go 1.26 핵심 문법과 동시성 모델

## 학습 순서

### 1. Basics
```go
// 변수, 상수, 타입
// 함수 (다중 반환, 가변 인자, 클로저)
// 구조체, 메서드
// 인터페이스 (덕 타이핑)
// 슬라이스, 맵
// 포인터
```

### 2. Error Handling
```go
// Go의 에러 핸들링 철학: "Errors are values"
// error 인터페이스
// errors.New, fmt.Errorf("%w", err)
// errors.Is, errors.As
// 커스텀 에러 타입
// sentinel errors vs wrapped errors
```

### 3. Concurrency
```go
// goroutine: 경량 스레드 (수KB 스택)
// channel: goroutine 간 통신
// select: 다중 채널 대기
// sync.WaitGroup: goroutine 그룹 완료 대기
// sync.Mutex: 공유 자원 보호
// context: 취소, 타임아웃, 값 전달
```

### 4. Generics (Go 1.26)
```go
// 타입 파라미터
// 타입 제약 (constraints)
// 자기참조 제네릭 (Go 1.26 신기능)
```

## TODO(human): 직접 구현해볼 것

각 디렉터리에 연습 문제를 넣어두었으니 직접 풀어보세요:

1. **basics/**: 간단한 CLI 계산기 만들기
2. **concurrency/**: 웹 크롤러 (goroutine으로 동시 요청)
3. **generics/**: 제네릭 Result<T, E> 타입 구현
4. **errors/**: 커스텀 에러 타입 계층 설계

## 핵심 원칙

- **Composition over Inheritance**: Go에는 상속이 없다. 인터페이스 + 구조체 임베딩
- **Accept interfaces, return structs**: 함수는 인터페이스를 받고 구체 타입을 반환
- **Make the zero value useful**: 구조체의 제로 값이 유용하도록 설계
- **Don't communicate by sharing memory; share memory by communicating**: channel 사용
