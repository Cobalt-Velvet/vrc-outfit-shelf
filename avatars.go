package main

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Avatar struct {
	ID      int
	Name    string
	Creator string
	ShopURL string
	Memo    string
}

type avatarPage struct {
	Avatar    Avatar
	Assets    []Asset
	OwnAssets []Asset
}

func (s *server) listAvatars(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	rows, err := s.pool.Query(req.Context(), "select avatar_name, avatar_id from avatars where user_id = $1", userID)
	if err != nil {
		slog.Error("query failed", "err", err, "user_id", userID)
		http.Error(w, "Query fail", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var avatars []Avatar
	for rows.Next() {
		var avatarName string
		var avatarID int
		if err := rows.Scan(&avatarName, &avatarID); err != nil {
			slog.Error("scan failed", "err", err, "user_id", userID)
			http.Error(w, "Scan failed", http.StatusInternalServerError)
			return
		}
		avatars = append(avatars, Avatar{Name: avatarName, ID: avatarID})
	}
	if err := rows.Err(); err != nil {
		slog.Error("rows failed", "err", err, "user_id", userID)
		http.Error(w, "db get fail", http.StatusInternalServerError)
		return
	}
	if err := s.tmpl.ExecuteTemplate(w, "avatars.html", avatars); err != nil {
		slog.Error("template execution failed", "err", err, "user_id", userID)
	}
}

func (s *server) createAvatar(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	avatarName := req.FormValue("avatar_name")
	creator := req.FormValue("creator")
	shopURL := req.FormValue("shop_url")
	memo := req.FormValue("memo")

	if avatarName == "" || creator == "" {
		http.Error(w, "アバター名・制作者は必須です", http.StatusBadRequest)
		return
	}

	if tooLong(avatarName, maxNameLen) || tooLong(creator, maxCreatorLen) || tooLong(shopURL, maxURLLen) || tooLong(memo, maxMemoLen) {
		http.Error(w, "アバター名・制作者は100文字、ショップURLは2048文字、メモは1000文字以内で入力してください", http.StatusBadRequest)
		return
	}

	_, err := s.pool.Exec(req.Context(),
		`insert into avatars (user_id, avatar_name, creator, shop_url, memo)
			values ($1, $2, $3, $4, $5)`, userID, avatarName, creator, shopURL, memo)
	if err != nil {
		slog.Error("insert failed", "err", err, "user_id", userID)
		http.Error(w, "db insert fail", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, req, "/avatars", http.StatusSeeOther)
}

func (s *server) showAvatar(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	targetAvatarTemp := req.PathValue("id")
	targetAvatarID, err := strconv.Atoi(targetAvatarTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	var avatar Avatar
	err = s.pool.QueryRow(req.Context(),
		`select avatar_name, 
				creator, 
				COALESCE(shop_url, ''),
				COALESCE(memo, '')
		from avatars WHERE avatar_id = $1 AND user_id = $2`,
		targetAvatarID, userID).Scan(
		&avatar.Name, &avatar.Creator, &avatar.ShopURL, &avatar.Memo)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "自分が所有しているAvatarではないか、存在しないAvatarです。", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.Error("select failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "db Select fail", http.StatusInternalServerError)
		return
	}
	avatar.ID = targetAvatarID

	rows, err := s.pool.Query(req.Context(),
		`SELECT assets.asset_name, assets.asset_id
		FROM compatibility
		JOIN assets ON assets.asset_id = compatibility.asset_id
		WHERE compatibility.avatar_id = $1`,
		targetAvatarID)
	if err != nil {
		slog.Error("query failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "Query fail", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var assets []Asset
	for rows.Next() {
		var assetName string
		var assetID int
		if err := rows.Scan(&assetName, &assetID); err != nil {
			slog.Error("scan failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
			http.Error(w, "Scan failed", http.StatusInternalServerError)
			return
		}
		assets = append(assets, Asset{Name: assetName, ID: assetID})
	}
	if err := rows.Err(); err != nil {
		slog.Error("rows failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "db get fail", http.StatusInternalServerError)
		return
	}

	rows, err = s.pool.Query(req.Context(), `
	select asset_name, asset_id from assets where user_id = $1
	AND NOT EXISTS (
		SELECT 1 FROM compatibility
		WHERE assets.asset_id = compatibility.asset_id
		AND compatibility.avatar_id = $2
	)`, userID, targetAvatarID)
	if err != nil {
		slog.Error("query failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "Query fail", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var ownAssets []Asset
	for rows.Next() {
		var assetName string
		var assetID int
		if err := rows.Scan(&assetName, &assetID); err != nil {
			slog.Error("scan failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
			http.Error(w, "Scan failed", http.StatusInternalServerError)
			return
		}
		ownAssets = append(ownAssets, Asset{Name: assetName, ID: assetID})
	}
	if err := rows.Err(); err != nil {
		slog.Error("rows failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "db get fail", http.StatusInternalServerError)
		return
	}

	page := avatarPage{Avatar: avatar, Assets: assets, OwnAssets: ownAssets}
	if err := s.tmpl.ExecuteTemplate(w, "avatar.html", page); err != nil {
		slog.Error("template execution failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
	}
}

func (s *server) deleteAvatar(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	targetAvatarIDTemp := req.PathValue("id")
	targetAvatarID, err := strconv.Atoi(targetAvatarIDTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	result, err := s.pool.Exec(req.Context(),
		`DELETE FROM avatars WHERE avatar_id = $1 AND user_id = $2`, targetAvatarID, userID)
	if err != nil {
		slog.Error("delete failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "db DELETE fail", http.StatusInternalServerError)
		return
	}

	countDel := result.RowsAffected()
	if countDel == 0 {
		http.NotFound(w, req)
		return
	}
	http.Redirect(w, req, "/avatars", http.StatusSeeOther)
}

func (s *server) updateAvatar(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	targetAvatarIDTemp := req.PathValue("id")
	targetAvatarID, err := strconv.Atoi(targetAvatarIDTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	avatarName := req.FormValue("avatar_name")
	creator := req.FormValue("creator")
	shopURL := req.FormValue("shop_url")
	memo := req.FormValue("memo")

	if avatarName == "" || creator == "" {
		http.Error(w, "アバター名・制作者は必須です", http.StatusBadRequest)
		return
	}

	if tooLong(avatarName, maxNameLen) || tooLong(creator, maxCreatorLen) || tooLong(shopURL, maxURLLen) || tooLong(memo, maxMemoLen) {
		http.Error(w, "アバター名・制作者は100文字、ショップURLは2048文字、メモは1000文字以内で入力してください", http.StatusBadRequest)
		return
	}

	result, err := s.pool.Exec(req.Context(),
		`UPDATE AVATARS SET 
		avatar_name = $1, 
		creator = $2, 
		shop_url = $3,
		memo = $4
		WHERE avatar_id = $5 AND user_id = $6`,
		avatarName, creator, shopURL, memo, targetAvatarID, userID)
	if err != nil {
		slog.Error("update failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "db UPDATE fail", http.StatusInternalServerError)
		return
	}

	countUpdate := result.RowsAffected()
	if countUpdate == 0 {
		http.NotFound(w, req)
		return
	}
	http.Redirect(w, req, "/avatars/"+strconv.Itoa(targetAvatarID), http.StatusSeeOther)
}

func (s *server) linkAsset(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	targetAvatarIDTemp := req.PathValue("id")
	targetAvatarID, err := strconv.Atoi(targetAvatarIDTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	targetLinkAssetIDTemp := req.FormValue("asset_id")
	targetLinkAssetID, err := strconv.Atoi(targetLinkAssetIDTemp)
	if err != nil {
		http.Error(w, "Status Bad Request", http.StatusBadRequest)
		return
	}

	checkResultRow, err := s.pool.Exec(req.Context(),
		`INSERT INTO compatibility (avatar_id, asset_id)
	SELECT $1, $2
	WHERE EXISTS (SELECT 1 FROM avatars WHERE avatar_id = $1 AND user_id = $3)
	AND EXISTS (SELECT 1 FROM assets WHERE asset_id = $2 AND user_id = $3)`, targetAvatarID, targetLinkAssetID, userID)
	var pgErr *pgconn.PgError

	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			slog.Info("duplicate key", "err", err, "avatar_id", targetAvatarID, "asset_id", targetLinkAssetID, "user_id", userID)
			http.Redirect(w, req, "/avatars/"+strconv.Itoa(targetAvatarID), http.StatusSeeOther)
			return
		}
		slog.Error("insert failed", "err", err, "avatar_id", targetAvatarID, "asset_id", targetLinkAssetID, "user_id", userID)
		http.Error(w, "db insert fail", http.StatusInternalServerError)
		return
	}

	if checkResultRow.RowsAffected() == 0 {
		http.NotFound(w, req)
		return
	}

	http.Redirect(w, req, "/avatars/"+strconv.Itoa(targetAvatarID), http.StatusSeeOther)
}

func (s *server) unlinkAsset(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	targetAvatarIDTemp := req.PathValue("id")
	targetAvatarID, err := strconv.Atoi(targetAvatarIDTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	targetAssetIDTemp := req.PathValue("assetID")
	targetAssetID, err := strconv.Atoi(targetAssetIDTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	result, err := s.pool.Exec(req.Context(),
		`DELETE FROM compatibility WHERE avatar_id = $1 AND asset_id = $2
		AND EXISTS (SELECT 1 FROM avatars WHERE avatar_id = $1 AND user_id = $3)
		AND EXISTS (SELECT 1 FROM assets WHERE asset_id = $2 AND user_id = $3)`, targetAvatarID, targetAssetID, userID)
	if err != nil {
		slog.Error("delete failed", "err", err, "user_id", userID, "asset_id", targetAssetID, "avatar_id", targetAvatarID)
		http.Error(w, "db DELETE fail", http.StatusInternalServerError)
		return
	}

	countDel := result.RowsAffected()
	if countDel == 0 {
		http.NotFound(w, req)
		return
	}
	http.Redirect(w, req, "/avatars/"+strconv.Itoa(targetAvatarID), http.StatusSeeOther)
}

func (s *server) editAvatarForm(w http.ResponseWriter, req *http.Request) {
	userID, ok := userIDFromContext(req.Context())
	if !ok {
		slog.Error("user ID not found in context")
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	targetAvatarIDTemp := req.PathValue("id")
	targetAvatarID, err := strconv.Atoi(targetAvatarIDTemp)
	if err != nil {
		http.NotFound(w, req)
		return
	}

	var avatar Avatar
	err = s.pool.QueryRow(req.Context(),
		`select avatar_name, 
				creator, 
				COALESCE(shop_url, ''),
				COALESCE(memo, '')
				from AVATARS
		WHERE avatar_id = $1 AND user_id = $2`,
		targetAvatarID, userID).Scan(
		&avatar.Name, &avatar.Creator, &avatar.ShopURL, &avatar.Memo)

	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "自分が所有しているAvatarではないか、存在しないAvatarです。", http.StatusNotFound)
		return
	}
	if err != nil {
		slog.Error("select failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
		http.Error(w, "db Select fail", http.StatusInternalServerError)
		return
	}

	avatar.ID = targetAvatarID
	if err := s.tmpl.ExecuteTemplate(w, "avatar_edit.html", avatar); err != nil {
		slog.Error("template execution failed", "err", err, "user_id", userID, "avatar_id", targetAvatarID)
	}
}
