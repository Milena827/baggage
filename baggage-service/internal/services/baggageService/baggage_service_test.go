package baggageService

import (
    "context"
    "errors"
    "testing"

    "baggage-service/internal/models"
    "baggage-service/internal/services/baggageService/mocks"

    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/suite"
)

type testBaggageCache struct {
    info      *models.BaggageInfo
    getErr    error
    setErr    error
    deleteErr error
    setCalls  int
    delCalls  int
}

func (c *testBaggageCache) GetBaggage(ctx context.Context, id uint64) (*models.BaggageInfo, error) {
    return c.info, c.getErr
}

func (c *testBaggageCache) SetBaggage(ctx context.Context, info *models.BaggageInfo) error {
    c.setCalls++
    return c.setErr
}

func (c *testBaggageCache) DeleteBaggage(ctx context.Context, id uint64) error {
    c.delCalls++
    return c.deleteErr
}

type BaggageServiceSuite struct {
    suite.Suite
    ctx     context.Context
    storage *mocks.MockBaggageStorage
    service *BaggageService
}

func (s *BaggageServiceSuite) SetupTest() {
    s.ctx = context.Background()
    s.storage = mocks.NewMockBaggageStorage(s.T())
    s.service = NewBaggageService(s.ctx, s.storage, nil, 2, 100, 2, 10)
}

func (s *BaggageServiceSuite) TestRegisterBaggageSuccess() {
    s.storage.EXPECT().
        RegisterBaggage(s.ctx, mock.MatchedBy(func(info *models.BaggageInfo) bool {
            return info.OwnerName == "Ivan Petrov" &&
                info.FlightNumber == "SU123" &&
                info.Status == "registered" &&
                info.CurrentLocation == "Terminal A, Check-in"
        })).
        Return(uint64(42), nil)

    id, err := s.service.RegisterBaggage(s.ctx, "Ivan Petrov", "SU123")

    s.NoError(err)
    s.Equal(uint64(42), id)
}

func (s *BaggageServiceSuite) TestRegisterBaggageStorageError() {
    wantErr := errors.New("database error")

    s.storage.EXPECT().
        RegisterBaggage(s.ctx, mock.Anything).
        Return(uint64(0), wantErr)

    id, err := s.service.RegisterBaggage(s.ctx, "Ivan Petrov", "SU123")

    s.Equal(uint64(0), id)
    s.ErrorIs(err, wantErr)
}

func (s *BaggageServiceSuite) TestRegisterBaggageInvalidOwnerName() {
    id, err := s.service.RegisterBaggage(s.ctx, "", "SU123")

    s.Equal(uint64(0), id)
    s.ErrorIs(err, models.ErrInvalidArgument)
}

func (s *BaggageServiceSuite) TestRegisterBaggageInvalidFlightNumber() {
    id, err := s.service.RegisterBaggage(s.ctx, "Ivan Petrov", "S")

    s.Equal(uint64(0), id)
    s.ErrorIs(err, models.ErrInvalidArgument)
}

func (s *BaggageServiceSuite) TestGetBaggageByIDSuccess() {
    want := &models.BaggageInfo{
        ID:              42,
        OwnerName:       "Ivan Petrov",
        FlightNumber:    "SU123",
        Status:          "registered",
        CurrentLocation: "Terminal A",
    }

    s.storage.EXPECT().
        GetBaggageByID(s.ctx, uint64(42)).
        Return(want, nil)

    got, err := s.service.GetBaggageByID(s.ctx, 42)

    s.NoError(err)
    s.Equal(want, got)
}

func (s *BaggageServiceSuite) TestGetBaggageByIDStorageError() {
    wantErr := errors.New("database error")

    s.storage.EXPECT().
        GetBaggageByID(s.ctx, uint64(42)).
        Return((*models.BaggageInfo)(nil), wantErr)

    got, err := s.service.GetBaggageByID(s.ctx, 42)

    s.Nil(got)
    s.ErrorIs(err, wantErr)
}

func (s *BaggageServiceSuite) TestGetBaggageByIDCacheHit() {
    cached := &models.BaggageInfo{
        ID:     42,
        Status: "loaded",
    }
    cache := &testBaggageCache{info: cached}
    s.service.baggageCache = cache

    got, err := s.service.GetBaggageByID(s.ctx, 42)

    s.NoError(err)
    s.Equal(cached, got)
    s.Equal(0, cache.setCalls)
}

func (s *BaggageServiceSuite) TestGetBaggageByIDCacheMiss() {
    want := &models.BaggageInfo{
        ID:     42,
        Status: "registered",
    }
    cache := &testBaggageCache{}
    s.service.baggageCache = cache

    s.storage.EXPECT().
        GetBaggageByID(s.ctx, uint64(42)).
        Return(want, nil)

    got, err := s.service.GetBaggageByID(s.ctx, 42)

    s.NoError(err)
    s.Equal(want, got)
    s.Equal(1, cache.setCalls)
}

func (s *BaggageServiceSuite) TestGetBaggageByIDCacheReadError() {
    want := &models.BaggageInfo{ID: 42, Status: "registered"}
    cache := &testBaggageCache{getErr: errors.New("redis error")}
    s.service.baggageCache = cache

    s.storage.EXPECT().
        GetBaggageByID(s.ctx, uint64(42)).
        Return(want, nil)

    got, err := s.service.GetBaggageByID(s.ctx, 42)

    s.NoError(err)
    s.Equal(want, got)
    s.Equal(1, cache.setCalls)
}

func (s *BaggageServiceSuite) TestGetBaggageByIDCacheWriteError() {
    want := &models.BaggageInfo{ID: 42, Status: "registered"}
    cache := &testBaggageCache{setErr: errors.New("redis write error")}
    s.service.baggageCache = cache

    s.storage.EXPECT().
        GetBaggageByID(s.ctx, uint64(42)).
        Return(want, nil)

    got, err := s.service.GetBaggageByID(s.ctx, 42)

    s.NoError(err)
    s.Equal(want, got)
    s.Equal(1, cache.setCalls)
}

func (s *BaggageServiceSuite) TestUpdateBaggageStatusSuccess() {
    cache := &testBaggageCache{}
    s.service.baggageCache = cache

    s.storage.EXPECT().
        UpdateBaggageStatus(s.ctx, uint64(42), "loaded", "Aircraft").
        Return(nil)

    err := s.service.UpdateBaggageStatus(s.ctx, 42, "loaded", "Aircraft")

    s.NoError(err)
    s.Equal(1, cache.delCalls)
}

func (s *BaggageServiceSuite) TestUpdateBaggageStatusStorageError() {
    wantErr := errors.New("database error")
    cache := &testBaggageCache{}
    s.service.baggageCache = cache

    s.storage.EXPECT().
        UpdateBaggageStatus(s.ctx, uint64(42), "loaded", "Aircraft").
        Return(wantErr)

    err := s.service.UpdateBaggageStatus(s.ctx, 42, "loaded", "Aircraft")

    s.ErrorIs(err, wantErr)
    s.Equal(0, cache.delCalls)
}

func (s *BaggageServiceSuite) TestUpdateBaggageStatusCacheDeleteError() {
    cache := &testBaggageCache{deleteErr: errors.New("redis delete error")}
    s.service.baggageCache = cache

    s.storage.EXPECT().
        UpdateBaggageStatus(s.ctx, uint64(42), "loaded", "Aircraft").
        Return(nil)

    err := s.service.UpdateBaggageStatus(s.ctx, 42, "loaded", "Aircraft")

    s.NoError(err)
    s.Equal(1, cache.delCalls)
}

func TestBaggageServiceSuite(t *testing.T) {
    suite.Run(t, new(BaggageServiceSuite))
}
