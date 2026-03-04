package testing

// TODO(human): Go 설치 후 아래 테스트를 직접 실행해보세요.
// go test -v ./...
//
// 테이블 드리븐 테스트 패턴:
// - 여러 케이스를 테이블로 정의하고 루프로 실행
// - 각 케이스에 이름을 붙여서 실패 시 쉽게 식별
// - Go의 가장 관용적인 테스트 패턴

// 아래는 httptest를 사용한 핸들러 통합 테스트의 구조입니다.
// 실제 구현은 Go 설치 후 진행하세요.

/*
func TestCreateEvent(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantType   string
	}{
		{
			name:       "valid event",
			body:       `{"title":"BTS Concert","venue":"KSPO Dome","event_date":"2026-06-01T19:00:00Z","open_date":"2026-05-01T10:00:00Z","total_seats":5000}`,
			wantStatus: 201,
		},
		{
			name:       "missing title",
			body:       `{"venue":"KSPO Dome","event_date":"2026-06-01T19:00:00Z","open_date":"2026-05-01T10:00:00Z","total_seats":5000}`,
			wantStatus: 400,
			wantType:   "bad_request",
		},
		{
			name:       "open_date after event_date",
			body:       `{"title":"BTS Concert","venue":"KSPO Dome","event_date":"2026-05-01T10:00:00Z","open_date":"2026-06-01T19:00:00Z","total_seats":5000}`,
			wantStatus: 400,
			wantType:   "bad_request",
		},
		{
			name:       "zero seats",
			body:       `{"title":"BTS Concert","venue":"KSPO Dome","event_date":"2026-06-01T19:00:00Z","open_date":"2026-05-01T10:00:00Z","total_seats":0}`,
			wantStatus: 400,
			wantType:   "bad_request",
		},
		{
			name:       "invalid json",
			body:       `{invalid}`,
			wantStatus: 400,
			wantType:   "bad_request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// httptest.NewRequest + httptest.NewRecorder 사용
			// router.ServeHTTP(w, req)
			// assert.Equal(t, tt.wantStatus, w.Code)
		})
	}
}

func TestListEvents_Pagination(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantPage   int
		wantLimit  int
	}{
		{"default pagination", "", 1, 20},
		{"custom page", "?page=2&limit=10", 2, 10},
		{"limit exceeds max", "?limit=200", 1, 100}, // max 100
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 테스트 구현
		})
	}
}
*/
