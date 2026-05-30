package usersync

import (
	"context"
	"testing"

	"github.com/flexi-kanban/chat-service/internal/domain"
	syncpb "github.com/flexi-kanban/chat-service/internal/usersync/pb"
	"google.golang.org/protobuf/proto"
)

type userProfileRepoMock struct {
	lastProfile domain.UserProfile
	upserted    bool
	current     map[string]domain.UserProfile
}

func (m *userProfileRepoMock) UpsertUserProfile(_ context.Context, profile domain.UserProfile) error {
	m.lastProfile = profile
	m.upserted = true
	if m.current == nil {
		m.current = map[string]domain.UserProfile{}
	}
	m.current[profile.UserID] = profile
	return nil
}

func (m *userProfileRepoMock) GetUserProfile(_ context.Context, userID string) (*domain.UserProfile, error) {
	if profile, ok := m.current[userID]; ok {
		copyProfile := profile
		return &copyProfile, nil
	}
	return nil, domain.ErrNotFound
}

func (m *userProfileRepoMock) GetUserProfiles(context.Context, []string) (map[string]domain.UserProfile, error) {
	return nil, nil
}

type ackProducerMock struct {
	key []byte
	ack *syncpb.Ack
}

func (m *ackProducerMock) ProduceAsync(_ context.Context, key []byte, msg proto.Message, onResult func(error)) error {
	m.key = append([]byte(nil), key...)
	ack, _ := msg.(*syncpb.Ack)
	if ack != nil {
		copyAck := *ack
		m.ack = &copyAck
	}
	if onResult != nil {
		onResult(nil)
	}
	return nil
}

func TestHandleMessageStoresUserProfileAndAcknowledges(t *testing.T) {
	repo := &userProfileRepoMock{}
	ackProducer := &ackProducerMock{}
	handler := NewHandler(repo, ackProducer)

	err := handler.HandleMessage(context.Background(), []byte("evt-1"), &syncpb.User{
		Id:        "cab724b0-bee2-4bd6-aafd-ca74e25d0220",
		Name:      "dmitrii321111",
		AvatarUrl: "/avatars/cab724b0-bee2-4bd6-aafd-ca74e25d0220/avatar.jpg",
		Email:     "test@example.com",
		SafeMode:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !repo.upserted {
		t.Fatal("expected profile upsert")
	}
	if repo.lastProfile.UserID != "cab724b0-bee2-4bd6-aafd-ca74e25d0220" {
		t.Fatalf("unexpected user id: %s", repo.lastProfile.UserID)
	}
	if repo.lastProfile.DisplayName != "dmitrii321111" {
		t.Fatalf("unexpected display name: %s", repo.lastProfile.DisplayName)
	}
	if repo.lastProfile.AvatarURL != "/avatars/cab724b0-bee2-4bd6-aafd-ca74e25d0220/avatar.jpg" {
		t.Fatalf("unexpected avatar url: %s", repo.lastProfile.AvatarURL)
	}
	if repo.lastProfile.Email != "test@example.com" {
		t.Fatalf("unexpected email: %s", repo.lastProfile.Email)
	}
	if !repo.lastProfile.SafeMode {
		t.Fatal("expected safe_mode=true")
	}
	if repo.lastProfile.UpdatedAt.IsZero() {
		t.Fatal("expected updated_at to be set")
	}
	if string(ackProducer.key) != "evt-1" {
		t.Fatalf("unexpected ack key: %s", string(ackProducer.key))
	}
	if ackProducer.ack == nil {
		t.Fatal("expected ack to be produced")
	}
	if ackProducer.ack.GetStatus() != syncpb.AckStatus_ACK_STATUS_SUCCESS {
		t.Fatalf("unexpected ack status: %s", ackProducer.ack.GetStatus())
	}
}

func TestHandleMessageInvokesCallbackOnAvatarChange(t *testing.T) {
	repo := &userProfileRepoMock{
		current: map[string]domain.UserProfile{
			"cab724b0-bee2-4bd6-aafd-ca74e25d0220": {
				UserID:      "cab724b0-bee2-4bd6-aafd-ca74e25d0220",
				DisplayName: "dmitrii321111",
				AvatarURL:   "/avatars/cab724b0-bee2-4bd6-aafd-ca74e25d0220/old.jpg",
				Email:       "test@example.com",
			},
		},
	}
	ackProducer := &ackProducerMock{}
	called := false
	handler := NewHandler(repo, ackProducer, func(previous *domain.UserProfile, current domain.UserProfile) {
		called = previous != nil &&
			previous.AvatarURL == "/avatars/cab724b0-bee2-4bd6-aafd-ca74e25d0220/old.jpg" &&
			current.AvatarURL == "/avatars/cab724b0-bee2-4bd6-aafd-ca74e25d0220/new.jpg"
	})

	err := handler.HandleMessage(context.Background(), []byte("evt-2"), &syncpb.User{
		Id:        "cab724b0-bee2-4bd6-aafd-ca74e25d0220",
		Name:      "dmitrii321111",
		AvatarUrl: "/avatars/cab724b0-bee2-4bd6-aafd-ca74e25d0220/new.jpg",
		Email:     "test@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected profile sync callback on avatar change")
	}
}
