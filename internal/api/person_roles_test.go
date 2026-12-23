package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"

	"bangumi-subject-go/internal/common"
	"bangumi-subject-go/internal/db"
)

// fetchPersonRoles 建库、写入 stmts 并请求 /api/persons/1/roles，返回条目列表。
func fetchPersonRoles(t *testing.T, stmts ...string) []roleWork {
	t.Helper()
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := db.InitSchema(conn); err != nil {
		t.Fatalf("InitSchema: %v", err)
	}
	stmts = append([]string{
		`INSERT INTO persons (id, name, type) VALUES (1, '水樹奈々', 1)`,
		`INSERT INTO subjects (id, type, name, date) VALUES (100, 2, '作品', '2020-01-01')`,
	}, stmts...)
	for _, s := range stmts {
		if _, err := conn.Exec(s); err != nil {
			t.Fatalf("exec %q: %v", s, err)
		}
	}
	cons, err := common.Load("")
	if err != nil {
		t.Fatalf("common.Load: %v", err)
	}
	h := &handler{db: conn, cons: cons}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/api/persons/:id/roles", h.getPersonRoles)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/persons/1/roles", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	var body struct {
		Data struct {
			Items []roleWork `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body.Data.Items
}

// 出演职务携带角色中文名、角色类型与出演方式，并按 主角→配角→…→未收录 排列在制作职位之后。
func TestPersonRolesCharacterInfo(t *testing.T) {
	items := fetchPersonRoles(t,
		`INSERT INTO characters (id, role, name, name_cn) VALUES
			(10, 1, 'フェイト', '菲特'), (11, 1, '客串角色', ''), (12, 1, '配角甲', ''),
			(13, 1, '旁白', ''), (14, 1, '未收录', '')`,
		`INSERT INTO subject_characters (character_id, subject_id, type, "order") VALUES
			(10, 100, 1, 5), (11, 100, 3, 0), (12, 100, 2, 0), (13, 100, 5, 0),
			(14, 999, 1, 0)`, // 14 只在别的条目中有番位，不能串到条目 100
		`INSERT INTO person_characters (person_id, subject_id, character_id, type) VALUES
			(1, 100, 14, 0), (1, 100, 11, 0), (1, 100, 13, 0), (1, 100, 12, 3), (1, 100, 10, 0)`,
		`INSERT INTO subject_persons (subject_id, person_id, position) VALUES (100, 1, 2)`,
	)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}

	cv := func(id int64, name, nameCN string, ct int, ctName string, cast int, castName string) personRole {
		return personRole{
			roleLabel: roleLabel{Text: "CV·" + name, CV: true},
			Character: &castCharacter{
				ID: id, Name: name, NameCN: nameCN,
				CharType: ct, CharTypeName: ctName, CastType: cast, CastTypeName: castName,
			},
		}
	}
	want := []personRole{
		{roleLabel: roleLabel{Text: "导演"}},
		cv(10, "フェイト", "菲特", 1, "主角", 0, "CV"),
		cv(12, "配角甲", "", 2, "配角", 3, "中配"),
		cv(11, "客串角色", "", 3, "客串", 0, "CV"),
		cv(13, "旁白", "", 5, "旁白", 0, "CV"),
		cv(14, "未收录", "", 0, "", 0, "CV"),
	}
	if got := items[0].Roles; !reflect.DeepEqual(got, want) {
		g, _ := json.MarshalIndent(got, "", "  ")
		t.Errorf("roles = %s", g)
	}
}

// 同一条目中的同名角色是不同角色，需各自保留；重复的制作职位仍合并。
func TestPersonRolesKeepsSameNameCharacters(t *testing.T) {
	items := fetchPersonRoles(t,
		`INSERT INTO characters (id, role, name) VALUES (20, 1, '母亲'), (21, 1, '母亲')`,
		`INSERT INTO subject_characters (character_id, subject_id, type) VALUES (20, 100, 3), (21, 100, 3)`,
		`INSERT INTO person_characters (person_id, subject_id, character_id) VALUES (1, 100, 20), (1, 100, 21)`,
		`INSERT INTO subject_persons (subject_id, person_id, position, appear_eps) VALUES (100, 1, 2, '1'), (100, 1, 2, '3')`,
	)
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	var chars []int64
	staff := 0
	for _, r := range items[0].Roles {
		if r.Character != nil {
			chars = append(chars, r.Character.ID)
		} else {
			staff++
		}
	}
	if want := []int64{20, 21}; !reflect.DeepEqual(chars, want) {
		t.Errorf("characters = %v, want %v", chars, want)
	}
	if staff != 1 {
		t.Errorf("staff roles = %d, want 1", staff)
	}
}
