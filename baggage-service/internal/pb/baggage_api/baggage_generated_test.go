package baggage_api

import (
	"testing"

	modelpb "baggage-service/internal/pb/models"

	"google.golang.org/protobuf/proto"
)

func TestGeneratedMessages(t *testing.T) {
	tests := []struct {
		name  string
		msg   proto.Message
		new   func() proto.Message
		check func(proto.Message)
	}{
		{
			name: "RegisterBaggageRequest",
			msg: &RegisterBaggageRequest{
				OwnerName:    "Иван Иванов",
				FlightNumber: "SU123",
			},
			new: func() proto.Message { return &RegisterBaggageRequest{} },
			check: func(m proto.Message) {
				v := m.(*RegisterBaggageRequest)
				if v.GetOwnerName() != "Иван Иванов" || v.GetFlightNumber() != "SU123" {
					t.Errorf("неверные поля RegisterBaggageRequest: %+v", v)
				}
			},
		},
		{
			name: "RegisterBaggageResponse",
			msg:  &RegisterBaggageResponse{Id: 42},
			new:  func() proto.Message { return &RegisterBaggageResponse{} },
			check: func(m proto.Message) {
				if m.(*RegisterBaggageResponse).GetId() != 42 {
					t.Error("неверный ID RegisterBaggageResponse")
				}
			},
		},
		{
			name: "GetBaggageByIDRequest",
			msg:  &GetBaggageByIDRequest{Id: 15},
			new:  func() proto.Message { return &GetBaggageByIDRequest{} },
			check: func(m proto.Message) {
				if m.(*GetBaggageByIDRequest).GetId() != 15 {
					t.Error("неверный ID GetBaggageByIDRequest")
				}
			},
		},
		{
			name: "GetBaggageByIDResponse",
			msg: &GetBaggageByIDResponse{
				Baggage: &modelpb.BaggageInfoModel{
					Id:              15,
					OwnerName:       "Пётр Петров",
					FlightNumber:    "SU456",
					Status:          "В пути",
					CurrentLocation: "Сортировочный центр",
				},
			},
			new: func() proto.Message { return &GetBaggageByIDResponse{} },
			check: func(m proto.Message) {
				v := m.(*GetBaggageByIDResponse).GetBaggage()
				if v == nil || v.GetId() != 15 || v.GetOwnerName() != "Пётр Петров" {
					t.Error("неверные данные багажа в GetBaggageByIDResponse")
				}
			},
		},
		{
			name: "UpdateBaggageStatusRequest",
			msg: &UpdateBaggageStatusRequest{
				Id:              21,
				Status:          "Получен",
				CurrentLocation: "Зона выдачи",
			},
			new: func() proto.Message { return &UpdateBaggageStatusRequest{} },
			check: func(m proto.Message) {
				v := m.(*UpdateBaggageStatusRequest)
				if v.GetId() != 21 || v.GetStatus() != "Получен" || v.GetCurrentLocation() != "Зона выдачи" {
					t.Errorf("неверные поля UpdateBaggageStatusRequest: %+v", v)
				}
			},
		},
		{
			name:  "UpdateBaggageStatusResponse",
			msg:   &UpdateBaggageStatusResponse{},
			new:   func() proto.Message { return &UpdateBaggageStatusResponse{} },
			check: func(proto.Message) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generated := tt.msg.(interface {
				Reset()
				String() string
				ProtoMessage()
				Descriptor() ([]byte, []int)
			})

			generated.ProtoMessage()

			generated.String()

			if tt.msg.ProtoReflect().Descriptor() == nil {
				t.Error("ProtoReflect() не вернул дескриптор")
			}

			raw, path := generated.Descriptor()
			if len(raw) == 0 || len(path) == 0 {
				t.Error("Descriptor() вернул пустые данные")
			}

			data, err := proto.Marshal(tt.msg)
			if err != nil {
				t.Fatalf("ошибка сериализации: %v", err)
			}

			decoded := tt.new()
			if err := proto.Unmarshal(data, decoded); err != nil {
				t.Fatalf("ошибка десериализации: %v", err)
			}

			tt.check(decoded)

			generated.Reset()
			if !proto.Equal(tt.msg, tt.new()) {
				t.Error("Reset() не сбросил сообщение")
			}
		})
	}
}

func TestGeneratedMessageNilGetters(t *testing.T) {
	var register *RegisterBaggageRequest
	if register.GetOwnerName() != "" || register.GetFlightNumber() != "" {
		t.Error("nil RegisterBaggageRequest должен возвращать пустые строки")
	}

	var registerResponse *RegisterBaggageResponse
	if registerResponse.GetId() != 0 {
		t.Error("nil RegisterBaggageResponse должен возвращать 0")
	}

	var getRequest *GetBaggageByIDRequest
	if getRequest.GetId() != 0 {
		t.Error("nil GetBaggageByIDRequest должен возвращать 0")
	}

	var getResponse *GetBaggageByIDResponse
	if getResponse.GetBaggage() != nil {
		t.Error("nil GetBaggageByIDResponse должен возвращать nil")
	}

	var updateRequest *UpdateBaggageStatusRequest
	if updateRequest.GetId() != 0 || updateRequest.GetStatus() != "" || updateRequest.GetCurrentLocation() != "" {
		t.Error("nil UpdateBaggageStatusRequest вернул неверные значения")
	}
}
