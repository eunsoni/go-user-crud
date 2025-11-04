package models

import "github.com/kamva/mgm/v3"

// User 모델: mgm.DefaultModel을 임베드하면 _id(ObjectID)와 타임스탬프 필드가 자동 관리됩니다.
type User struct {
	mgm.DefaultModel `bson:",inline"`
	Name             string `bson:"name"  json:"name"`
	Email            string `bson:"email" json:"email"`
	Age              int    `bson:"age"   json:"age"`
}
