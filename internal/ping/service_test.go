package ping

import "testing"

type MockRepository struct {
	GetPingStatusFunc func() string
}

func (m *MockRepository) GetPingStatus() string {
	if m.GetPingStatusFunc != nil {
		return m.GetPingStatusFunc()
	}
	return ""
}

func TestService_ExecutePing(t *testing.T) {
	mockRepo := &MockRepository{
		GetPingStatusFunc: func() string {
			return "test-pong"
		},
	}

	service := NewService(mockRepo)

	result := service.ExecutePing()

	expected := "test-pong"
	if result != expected {
		t.Errorf("ExecutePing() = %q, want %q", result, expected)
	}
}
