package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestDeleteAssetNotOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/assets/1/delete", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 2)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.deleteAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	countRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT count(*) FROM assets WHERE asset_id = 1`).Scan(&countRow)
	if err != nil {
		t.Fatalf("SCAN asset FAIL : %v", err)
	}
	if countRow != 1 {
		t.Errorf("count = %v, want %v", countRow, 1)
	}

}

func TestDeleteAssetOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/assets/1/delete", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.deleteAsset(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	countRow := 0
	err = srv.pool.QueryRow(context.Background(), `SELECT count(*) FROM assets WHERE asset_id = 1`).Scan(&countRow)
	if err != nil {
		t.Fatalf("SCAN asset FAIL : %v", err)
	}
	if countRow != 0 {
		t.Errorf("count = %v, want %v", countRow, 0)
	}

}

func TestUpdateAssetOwner(t *testing.T) {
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

	req := httptest.NewRequest("POST", "/assets/1/edit", strings.NewReader("asset_name=NewKipfel!&creator=Anonymous Kipfel&asset_category=other"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.updateAsset(rec, req)
	want := http.StatusSeeOther
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	checkRow := ""
	err = srv.pool.QueryRow(context.Background(), `SELECT asset_name FROM assets WHERE asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("SCAN asset FAIL : %v", err)
	}
	if checkRow != "NewKipfel!" {
		t.Errorf("asset_name = %v, want %v", checkRow, "NewKipfel!")
	}
}

func TestUpdateAssetNotOwner(t *testing.T) {
	srv := newTestServer(t)
	_, err := srv.pool.Exec(context.Background(), `
	INSERT INTO USERS (login_id, password_hash) 
	VALUES ('testUser1', 'hoge1'), ('testUser2', 'hoge')`)
	if err != nil {
		t.Fatalf("INSERT users FAIL : %v", err)
	}
	_, err = srv.pool.Exec(context.Background(), `
	INSERT INTO ASSETS (user_id, asset_name, creator, asset_category) 
	VALUES (1, 'testAsset', 'Anonymous Kipfel', 'other')`)
	if err != nil {
		t.Fatalf("INSERT asset FAIL : %v", err)
	}

	req := httptest.NewRequest("POST", "/assets/1/edit", strings.NewReader("asset_name=NewKipfel!&creator=Anonymous Kipfel&asset_category=other"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 2)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.updateAsset(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	checkRow := ""
	err = srv.pool.QueryRow(context.Background(), `SELECT asset_name FROM assets WHERE asset_id = 1`).Scan(&checkRow)
	if err != nil {
		t.Fatalf("SCAN asset FAIL : %v", err)
	}
	if checkRow != "testAsset" {
		t.Errorf("asset_name = %v, want %v", checkRow, "testAsset")
	}
}

func TestCreateAssetInvalidCategory(t *testing.T) {

	invalidCats := []string{"weapon", "Clothing", "clothing "}

	srv := &server{}
	for _, cat := range invalidCats {
		req := httptest.NewRequest("POST", "/assets", strings.NewReader(url.Values{"asset_name": {"Kipfel broom"}, "creator": {"Anonymous Kipfel"}, "asset_category": {cat}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		ctx := context.WithValue(req.Context(), userIDKey{}, 1)
		req = req.WithContext(ctx)

		srv.createAsset(rec, req)
		want := http.StatusBadRequest
		if rec.Code != want {
			t.Errorf("catNow = %q, status = %v, want %v", cat, rec.Code, want)
		}
	}
}

func TestUpdateAssetInvalidCategory(t *testing.T) {

	invalidCats := []string{"weapon", "Clothing", "clothing "}

	srv := &server{}
	for _, cat := range invalidCats {
		req := httptest.NewRequest("POST", "/assets/1/edit", strings.NewReader(url.Values{"asset_name": {"Kipfel broom"}, "creator": {"Anonymous Kipfel"}, "asset_category": {cat}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		ctx := context.WithValue(req.Context(), userIDKey{}, 1)
		req = req.WithContext(ctx)
		req.SetPathValue("id", "1")

		srv.updateAsset(rec, req)
		want := http.StatusBadRequest
		if rec.Code != want {
			t.Errorf("catNow = %q, status = %v, want %v", cat, rec.Code, want)
		}
	}
}

func TestCreateAssetTooLong(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value string
	}{
		{"name 101", "asset_name", strings.Repeat("a", 101)},
		{"name 101 ja", "asset_name", strings.Repeat("あ", 101)},
		{"creator 101", "creator", strings.Repeat("a", 101)},
		{"url 2049", "shop_url", strings.Repeat("a", 2049)},
		{"memo 1001", "memo", strings.Repeat("a", 1001)},
	}

	srv := &server{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			form := url.Values{"asset_name": {"Kipfel Broom"}, "creator": {"Anonymous Kipfel"}, "asset_category": {"other"}}
			form.Set(c.field, c.value)
			req := httptest.NewRequest("POST", "/assets", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			ctx := context.WithValue(req.Context(), userIDKey{}, 1)
			req = req.WithContext(ctx)

			srv.createAsset(rec, req)
			want := http.StatusBadRequest
			if rec.Code != want {
				t.Errorf("status = %v, want %v", rec.Code, want)
			}
		})
	}
}

func TestUpdateAssetTooLong(t *testing.T) {
	cases := []struct {
		name  string
		field string
		value string
	}{
		{"name 101", "asset_name", strings.Repeat("a", 101)},
		{"name 101 ja", "asset_name", strings.Repeat("あ", 101)},
		{"creator 101", "creator", strings.Repeat("a", 101)},
		{"url 2049", "shop_url", strings.Repeat("a", 2049)},
		{"memo 1001", "memo", strings.Repeat("a", 1001)},
	}

	srv := &server{}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			form := url.Values{"asset_name": {"Kipfel Broom"}, "creator": {"Anonymous Kipfel"}, "asset_category": {"other"}}
			form.Set(c.field, c.value)
			req := httptest.NewRequest("POST", "/assets/1/edit", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			ctx := context.WithValue(req.Context(), userIDKey{}, 1)
			req = req.WithContext(ctx)
			req.SetPathValue("id", "1")

			srv.updateAsset(rec, req)
			want := http.StatusBadRequest
			if rec.Code != want {
				t.Errorf("status = %v, want %v", rec.Code, want)
			}
		})
	}
}

func TestEditAssetFormOwner(t *testing.T) {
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

	req := httptest.NewRequest("GET", "/assets/1/edit", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.editAssetForm(rec, req)
	want := http.StatusOK
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "testAsset") {
		t.Errorf("body does not contain %q", "testAsset")
	}
}

func TestEditAssetFormNotOwner(t *testing.T) {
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

	req := httptest.NewRequest("GET", "/assets/1/edit", nil)
	req.SetPathValue("id", "1")
	ctx := context.WithValue(req.Context(), userIDKey{}, 1)
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	srv.editAssetForm(rec, req)
	want := http.StatusNotFound
	if rec.Code != want {
		t.Errorf("status = %v, want %v", rec.Code, want)
	}
	body := rec.Body.String()
	if strings.Contains(body, "testAsset") {
		t.Errorf("body contains %q", "testAsset")
	}
}
