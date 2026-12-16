package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestCreateAvatarSuccess(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	req := httptest.NewRequest("POST", "/avatars", strings.NewReader("avatar_name=testkipfel&creator=coolkipfel"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.createAvatar(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	wantLocation := "/avatars"
	if rec.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec.Result().Header.Get("Location"), wantLocation)
	}

	var checkUserID int
	err = srv.pool.QueryRow(context.Background(), `
	SELECT user_id FROM avatars WHERE avatar_name = 'testkipfel'`).Scan(&checkUserID)
	wantID := 1
	if err != nil {
		t.Fatalf("SELECT avatar FAIL : %v", err)
	}

	if checkUserID != wantID {
		t.Errorf("user_id = %v, want %v", checkUserID, wantID)
	}
}

func TestCreateAvatarEmptyName(t *testing.T) {
	srv := &server{}
	req := httptest.NewRequest("POST", "/avatars", strings.NewReader("creator=coolkipfel"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.createAvatar(rec, req)
	want := http.StatusBadRequest
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
}

func TestLinkAssetOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	req := httptest.NewRequest("POST", "/avatars/1/assets", strings.NewReader("asset_id=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	srv.linkAsset(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 1 {
		t.Errorf("comp row = %v, want %v", checkRow, 1)
	}

	wantLocation := "/avatars/1"
	if rec.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec.Result().Header.Get("Location"), wantLocation)
	}
}

func TestLinkAssetNotOwnerAsset(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge2')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (2, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	req := httptest.NewRequest("POST", "/avatars/1/assets", strings.NewReader("asset_id=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	srv.linkAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 1
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 0 {
		t.Errorf("comp row = %v, want %v", checkRow, 0)
	}
}

func TestLinkAssetNotOwnerAvatar(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge2')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (2, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	req := httptest.NewRequest("POST", "/avatars/1/assets", strings.NewReader("asset_id=1"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	rec := httptest.NewRecorder()

	srv.linkAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 1
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 0 {
		t.Errorf("comp row = %v, want %v", checkRow, 0)
	}
}

func TestLinkAssetDuplicate(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	req1 := httptest.NewRequest("POST", "/avatars/1/assets", strings.NewReader("asset_id=1"))
	req1.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx1 := context.WithValue(req1.Context(), userIDKey{}, 1)
	req1 = req1.WithContext(ctx1)
	req1.SetPathValue("id", "1")
	rec1 := httptest.NewRecorder()

	req2 := httptest.NewRequest("POST", "/avatars/1/assets", strings.NewReader("asset_id=1"))
	req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx2 := context.WithValue(req2.Context(), userIDKey{}, 1)
	req2 = req2.WithContext(ctx2)
	req2.SetPathValue("id", "1")
	rec2 := httptest.NewRecorder()

	srv.linkAsset(rec1, req1)
	want := http.StatusSeeOther
	if rec1.Code != want {
		t.Errorf("status = %v, want %v", rec1.Code, want)
	}

	checkRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 1 {
		t.Errorf("comp row = %v, want %v", checkRow, 1)
	}

	wantLocation := "/avatars/1"
	if rec1.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec1.Result().Header.Get("Location"), wantLocation)
	}

	srv.linkAsset(rec2, req2)
	want = http.StatusSeeOther
	if rec2.Code != want {
		t.Errorf("status = %v, want %v", rec2.Code, want)
	}

	checkRow = 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 1 {
		t.Errorf("comp row = %v, want %v", checkRow, 1)
	}

	wantLocation = "/avatars/1"
	if rec2.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec2.Result().Header.Get("Location"), wantLocation)
	}
}

func TestCreateAvatarTooLong(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value string
	}{
		{"name 101", "avatar_name", strings.Repeat("a", 101)},
		{"name 101 ja", "avatar_name", strings.Repeat("あ", 101)},
		{"creator 101", "creator", strings.Repeat("a", 101)},
		{"url 2049", "shop_url", strings.Repeat("a", 2049)},
		{"memo 1001", "memo", strings.Repeat("a", 1001)},
	}

	srv := &server{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			form := url.Values{"avatar_name": {"Rainbow Kipfel"}, "creator": {"Anonymous Kipfel"}}
			form.Set(c.field, c.value)
			req := httptest.NewRequest("POST", "/avatars", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			ctx := context.WithValue(req.Context(), userIDKey{}, 1)
			req = req.WithContext(ctx)

			srv.createAvatar(rec, req)
			want := http.StatusBadRequest
			if rec.Code != want {
				t.Errorf("status = %v, want %v", rec.Code, want)
			}
		})
	}
}

func TestCreateAvatarMaxLength(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value string
	}{
		{"name 100", "avatar_name", strings.Repeat("a", 100)},
		{"name 100 ja", "avatar_name", strings.Repeat("あ", 100)},
		{"creator 100", "creator", strings.Repeat("a", 100)},
		{"url 2048", "shop_url", strings.Repeat("a", 2048)},
		{"memo 1000", "memo", strings.Repeat("a", 1000)},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := newTestServer(t)
			_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
			if err != nil {
				t.Fatalf("INSERT users FAIL : %v", err)
			}
			form := url.Values{"avatar_name": {"Rainbow Kipfel"}, "creator": {"Anonymous Kipfel"}}
			form.Set(c.field, c.value)
			req := httptest.NewRequest("POST", "/avatars", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			ctx := context.WithValue(req.Context(), userIDKey{}, 1)
			req = req.WithContext(ctx)
			rec := httptest.NewRecorder()

			srv.createAvatar(rec, req)
			want := http.StatusSeeOther
			if rec.Code != want {
				t.Errorf("status = %v, want %v", rec.Code, want)
			}

			wantLocation := "/avatars"
			if rec.Result().Header.Get("Location") != wantLocation {
				t.Errorf("location = %v, want %v", rec.Result().Header.Get("Location"), wantLocation)
			}

			var count int
			err = srv.pool.QueryRow(context.Background(), `
	SELECT COUNT(*) FROM avatars`).Scan(&count)
			wantCount := 1
			if err != nil {
				t.Fatalf("SELECT avatar FAIL : %v", err)
			}

			if count != wantCount {
				t.Errorf("count = %v, want %v", count, wantCount)
			}
		})
	}
}

func TestDeleteAvatarNotOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/delete", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 2)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.deleteAvatar(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	countRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT count(*) FROM avatars WHERE avatar_id = 1`).Scan(&countRow)
	if err != nil {
		t.Fatalf("SCAN avatar FAIL : %v", err)
	}
	if countRow != 1 {
		t.Errorf("count = %v, want %v", countRow, 1)
	}

}

func TestDeleteAvatarOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category)
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO compatibility (avatar_id, asset_id) VALUES (1, 1)`)
	if err != nil {
		t.Fatalf("INSERT compatibility FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/delete", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.deleteAvatar(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	countRow := 0
	compatibilityCount := 0
	assetCount := 1
	err = srv.pool.QueryRow(context.Background(), `SELECT count(*) FROM avatars WHERE avatar_id = 1`).Scan(&countRow)
	if err != nil {
		t.Fatalf("SCAN avatar FAIL : %v", err)
	}
	if countRow != 0 {
		t.Errorf("count = %v, want %v", countRow, 0)
	}
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility`).Scan(&compatibilityCount)
	if err != nil {
		t.Fatalf("SCAN compatibility FAIL : %v", err)
	}
	if compatibilityCount != 0 {
		t.Errorf("compatibility count = %v, want %v", compatibilityCount, 0)
	}
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM assets`).Scan(&assetCount)
	if err != nil {
		t.Fatalf("SCAN asset FAIL : %v", err)
	}
	if assetCount != 1 {
		t.Errorf("asset count = %v, want %v", assetCount, 1)
	}
}

func TestUnlinkAssetOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO compatibility (avatar_id, asset_id) VALUES (1, 1)`)
	if err != nil {
		t.Fatalf("INSERT compatibility FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/assets/1/delete", nil)
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	req.SetPathValue("assetID", "1")
	rec := httptest.NewRecorder()

	srv.unlinkAsset(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 0 {
		t.Errorf("comp row = %v, want %v", checkRow, 0)
	}

	wantLocation := "/avatars/1"
	if rec.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec.Result().Header.Get("Location"), wantLocation)
	}
}

func TestUnlinkAssetNotLinked(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/assets/1/delete", nil)
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	req.SetPathValue("assetID", "1")
	rec := httptest.NewRecorder()

	srv.unlinkAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 0 {
		t.Errorf("comp row = %v, want %v", checkRow, 0)
	}
}

func TestUnlinkAssetNotOwnerAvatar(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser2', 'hoge2')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (2, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO compatibility (avatar_id, asset_id) VALUES (1, 1)`)
	if err != nil {
		t.Fatalf("INSERT compatibility FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/assets/1/delete", nil)
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	req.SetPathValue("assetID", "1")
	rec := httptest.NewRecorder()

	srv.unlinkAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 1 {
		t.Errorf("comp row = %v, want %v", checkRow, 1)
	}
}

func TestUnlinkAssetNotOwnerAsset(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser2', 'hoge2')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (2, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO compatibility (avatar_id, asset_id) VALUES (1, 1)`)
	if err != nil {
		t.Fatalf("INSERT compatibility FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/assets/1/delete", nil)
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	req.SetPathValue("id", "1")
	req.SetPathValue("assetID", "1")
	rec := httptest.NewRecorder()

	srv.unlinkAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}

	checkRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM compatibility WHERE avatar_id = 1 AND asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("COUNT Query Fail : %v", err)
	}
	if checkRow != 1 {
		t.Errorf("comp row = %v, want %v", checkRow, 1)
	}
}

func TestUpdateAvatarOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO avatars (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/edit", strings.NewReader("avatar_name=NewKipfel&creator=Anonymous"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.updateAvatar(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	checkRow := ""
	err = srv.pool.QueryRow(context.Background(), `SELECT avatar_name FROM avatars WHERE avatar_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("SCAN avatar FAIL : %v", err)
	}
	if checkRow != "NewKipfel" {
		t.Errorf("avatar_name = %v, want %v", checkRow, "NewKipfel")
	}

	wantLocation := "/avatars/1"
	if rec.Result().Header.Get("Location") != wantLocation {
		t.Errorf("location = %v, want %v", rec.Result().Header.Get("Location"), wantLocation)
	}
}

func TestUpdateAvatarNotOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO avatars (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/avatars/1/edit", strings.NewReader("avatar_name=NewKipfel&creator=Anonymous"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 2)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.updateAvatar(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	checkRow := ""
	err = srv.pool.QueryRow(context.Background(), `SELECT avatar_name FROM avatars WHERE avatar_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("SCAN avatar FAIL : %v", err)
	}
	if checkRow != "testAvatar" {
		t.Errorf("avatar_name = %v, want %v", checkRow, "testAvatar")
	}
}

func TestUpdateAvatarTooLong(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value string
	}{
		{"name 101", "avatar_name", strings.Repeat("a", 101)},
		{"name 101 ja", "avatar_name", strings.Repeat("あ", 101)},
		{"creator 101", "creator", strings.Repeat("a", 101)},
		{"url 2049", "shop_url", strings.Repeat("a", 2049)},
		{"memo 1001", "memo", strings.Repeat("a", 1001)},
	}

	srv := &server{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			form := url.Values{"avatar_name": {"Rainbow Kipfel"}, "creator": {"Anonymous Kipfel"}}
			form.Set(c.field, c.value)
			req := httptest.NewRequest("POST", "/avatars/1/edit", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			ctx := context.WithValue(req.Context(), userIDKey{}, 1)
			req = req.WithContext(ctx)
			req.SetPathValue("id", "1")

			srv.updateAvatar(rec, req)
			want := http.StatusBadRequest
			if rec.Code != want {
				t.Errorf("status = %v, want %v", rec.Code, want)
			}
		})
	}
}

func TestEditAvatarFormOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("GET", "/avatars/1/edit", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.editAvatarForm(rec, req)
	want := http.StatusOK
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "testAvatar") {
		t.Errorf("body does not contain %q", "testAvatar")
	}
}

func TestEditAvatarFormNotOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge2')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (2, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("GET", "/avatars/1/edit", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.editAvatarForm(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if strings.Contains(body, "testAvatar") {
		t.Errorf("body contains %q", "testAvatar")
	}
}

func TestShowAvatarOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("GET", "/avatars/1", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.showAvatar(rec, req)
	want := http.StatusOK
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "testAvatar") {
		t.Errorf("body does not contain %q", "testAvatar")
	}
}

func TestShowAvatarNotOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge2')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (2, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}

	req := httptest.NewRequest("GET", "/avatars/1", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.showAvatar(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if strings.Contains(body, "testAvatar") {
		t.Errorf("body contains %q", "testAvatar")
	}
}

func TestShowAvatarExcludesLinkedAssets(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO AVATARS (user_id, avatar_name, creator) 
	VALUES (1, 'testAvatar', 'Anonymous Kipfel')`)
	if err != nil {
		t.Fatalf("INSERT avatar FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset1', 'Anonymous Kipfel', 'other'), (1, 'testAsset2', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO compatibility (avatar_id, asset_id) VALUES (1, 1)`)
	if err != nil {
		t.Fatalf("INSERT compatibility FAIL : %v", err)
	}

	req := httptest.NewRequest("GET", "/avatars/1", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.showAvatar(rec, req)
	want := http.StatusOK
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "testAvatar") {
		t.Errorf("body does not contain %q", "testAvatar")
	}

	if !strings.Contains(body, `<option value="2">`) {
		t.Errorf("body does not contain %q", `<option value="2">`)
	}

	if strings.Contains(body, `<option value="1">`) {
		t.Errorf("body contains %q", `<option value="1">`)
	}
}
