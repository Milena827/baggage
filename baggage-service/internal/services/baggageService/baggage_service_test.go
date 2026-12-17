package baggageService

import (
	"context"
	"testing"

	"baggage-service/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Моки для тестов
type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) RegisterBaggage(ctx context.Context, info *models.BaggageInfo) (uint64, error) {
	args := m.Called(ctx, info)
	return args.Get(0).(uint64), args.Error(1)
}

func (m *MockStorage) GetBaggageByID(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.BaggageInfo), args.Error(1)
}

func (m *MockStorage) UpdateBaggageStatus(ctx context.Context, id uint64, status, location string) error {
	args := m.Called(ctx, id, status, location)
	return args.Error(0)
}

type MockCache struct {
	mock.Mock
}

func (m *MockCache) GetBaggage(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.BaggageInfo), args.Error(1)
}

func (m *MockCache) SetBaggage(ctx context.Context, info *models.BaggageInfo) error {
	args := m.Called(ctx, info)
	return args.Error(0)
}

func (m *MockCache) DeleteBaggage(ctx context.Context, id uint64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Тесты
func TestRegisterBaggage_Success(t *testing.T) {
	mockStorage := new(MockStorage)
	mockCache := new(MockCache)
	service := NewBaggageService(mockStorage, mockCache, 2, 50, 3, 10)

	mockStorage.On("RegisterBaggage", mock.Anything, mock.MatchedBy(func(i *models.BaggageInfo) bool {
		return i.OwnerName == "Иван" && i.FlightNumber == "SU123"
	})).Return(uint64(1), nil)

	id, err := service.RegisterBaggage(context.Background(), "Иван", "SU123")

	assert.NoError(t, err)
	assert.Equal(t, uint64(1), id)
	mockStorage.AssertExpectations(t)
}

func TestRegisterBaggage_InvalidName(t *testing.T) {
	mockStorage := new(MockStorage)
	mockCache := new(MockCache)
	service := NewBaggageService(mockStorage, mockCache, 2, 50, 3, 10)

	_, err := service.RegisterBaggage(context.Background(), "А", "SU123")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "некорректная длина имени")
}

func TestGetBaggageByID_FromCache(t *testing.T) {
	mockStorage := new(MockStorage)
	mockCache := new(MockCache)
	service := NewBaggageService(mockStorage, mockCache, 2, 50, 3, 10)

	cachedInfo := &models.BaggageInfo{ID: 1, OwnerName: "Иван"}
	mockCache.On("GetBaggage", mock.Anything, uint64(1)).Return(cachedInfo, nil)

	info, err := service.GetBaggageByID(context.Background(), 1)

	assert.NoError(t, err)
	assert.Equal(t, "Иван", info.OwnerName)
	mockStorage.AssertNotCalled(t, "GetBaggageByID") // БД не должна вызываться!
	mockCache.AssertExpectations(t)
}

func TestUpdateBaggageStatus_Success(t *testing.T) {
	mockStorage := new(MockStorage)
	mockCache := new(MockCache)
	service := NewBaggageService(mockStorage, mockCache, 2, 50, 3, 10)

	mockStorage.On("UpdateBaggageStatus", mock.Anything, uint64(1), "scanning", "Belt 7").Return(nil)
	mockCache.On("DeleteBaggage", mock.Anything, uint64(1)).Return(nil)

	err := service.UpdateBaggageStatus(context.Background(), 1, "scanning", "Belt 7")

	assert.NoError(t, err)
	mockStorage.AssertExpectations(t)
	mockCache.AssertExpectations(t)
}
