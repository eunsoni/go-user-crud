package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"go-crud-app/internal/models"

	"github.com/kamva/mgm/v3"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// toUserResp converts models.User to a JSON-friendly map exposing _id as hex string.
func toUserResp(u *models.User) map[string]interface{} {
	idStr := ""
	if !u.ID.IsZero() {
		idStr = u.ID.Hex()
	}
	return map[string]interface{}{
		"id":    idStr,
		"name":  u.Name,
		"email": u.Email,
		"age":   u.Age,
	}
}

// CreateUser - POST /users (mgm.Create 사용)
func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var payload struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Age   int    `json:"age"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user := &models.User{
		Name:  payload.Name,
		Email: payload.Email,
		Age:   payload.Age,
	}

	// mgm으로 생성하면 user.ID가 자동 채워짐
	if err := mgm.Coll(user).Create(user); err != nil {
		http.Error(w, "DB insert error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(toUserResp(user))
}

// GetUsers - GET /users
func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	col := mgm.Coll(&models.User{}).Collection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cur, err := col.Find(ctx, bson.D{})
	if err != nil {
		http.Error(w, "DB find error", http.StatusInternalServerError)
		return
	}
	defer cur.Close(ctx)

	var users []models.User
	if err := cur.All(ctx, &users); err != nil {
		http.Error(w, "DB decode error", http.StatusInternalServerError)
		return
	}

	out := make([]map[string]interface{}, 0, len(users))
	for i := range users {
		out = append(out, toUserResp(&users[i]))
	}
	json.NewEncoder(w).Encode(out)
}

// GetUserById - GET /users/{id} (id is ObjectID hex)
func GetUserById(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	idStr = strings.Trim(idStr, "/")
	oid, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	col := mgm.Coll(&models.User{}).Collection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.User
	if err := col.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&user); err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(toUserResp(&user))
}

// UpdateUser - PUT /users/{id} (부분 업데이트 허용)
func UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	idStr = strings.Trim(idStr, "/")
	oid, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var payload struct {
		Name  *string `json:"name"`
		Email *string `json:"email"`
		Age   *int    `json:"age"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	update := bson.M{}
	if payload.Name != nil {
		update["name"] = *payload.Name
	}
	if payload.Email != nil {
		update["email"] = *payload.Email
	}
	if payload.Age != nil {
		update["age"] = *payload.Age
	}
	if len(update) == 0 {
		http.Error(w, "No fields to update", http.StatusBadRequest)
		return
	}

	col := mgm.Coll(&models.User{}).Collection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := col.UpdateOne(ctx, bson.D{{Key: "_id", Value: oid}}, bson.M{"$set": update})
	if err != nil {
		http.Error(w, "DB update error", http.StatusInternalServerError)
		return
	}
	if res.MatchedCount == 0 {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var user models.User
	if err := col.FindOne(ctx, bson.D{{Key: "_id", Value: oid}}).Decode(&user); err != nil {
		http.Error(w, "DB read error", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(toUserResp(&user))
}

// DeleteUser - DELETE /users/{id}
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	idStr = strings.Trim(idStr, "/")
	oid, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	col := mgm.Coll(&models.User{}).Collection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := col.DeleteOne(ctx, bson.D{{Key: "_id", Value: oid}})
	if err != nil {
		http.Error(w, "DB delete error", http.StatusInternalServerError)
		return
	}
	if res.DeletedCount == 0 {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
