package entity

import "time"

type Order struct {
    ID        uint
    UserID    uint
    Amount    int64
    CreatedAt time.Time
    UpdatedAt time.Time
}
