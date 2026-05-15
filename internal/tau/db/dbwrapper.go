package db

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	"sagu.hiragi.com/configs"
)

var db *sql.DB

func Connect() error {
	var err error

	conf := configs.GetDB()

	sc := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s",
		conf.Host, conf.Port, conf.User, conf.Pass, conf.Database)

	db, err = sql.Open("postgres", sc)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(50)
	db.SetConnMaxLifetime(3 * time.Minute)

	err = db.Ping()
	if err != nil {
		return err
	}

	return nil
}

func GetDB() *sql.DB {
	return db
}

func GetAll(query string, args ...any) ([]map[string]any, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columnTypes, err := rows.ColumnTypes()

	if err != nil {
		return nil, err
	}

	count := len(columnTypes)
	finalRows := []map[string]any{}

	for rows.Next() {
		scanArgs := make([]any, count)

		for i, v := range columnTypes {
			switch v.DatabaseTypeName() {
			case "VARCHAR", "TEXT", "UUID", "TIMESTAMP":
				scanArgs[i] = new(sql.NullString)
			case "BOOL":
				scanArgs[i] = new(sql.NullBool)
			case "INT4":
				scanArgs[i] = new(sql.NullInt64)
			default:
				scanArgs[i] = new(sql.NullString)
			}
		}

		err := rows.Scan(scanArgs...)

		if err != nil {
			return nil, err
		}

		masterData := map[string]any{}

		for i, v := range columnTypes {

			if z, ok := (scanArgs[i]).(*sql.NullBool); ok {
				if !z.Valid {
					masterData[v.Name()] = nil
				} else {
					masterData[v.Name()] = z.Bool
				}
				continue
			}

			if z, ok := (scanArgs[i]).(*sql.NullString); ok {
				masterData[v.Name()] = z.String
				continue
			}

			if z, ok := (scanArgs[i]).(*sql.NullInt64); ok {
				masterData[v.Name()] = z.Int64
				continue
			}

			if z, ok := (scanArgs[i]).(*sql.NullFloat64); ok {
				masterData[v.Name()] = z.Float64
				continue
			}

			if z, ok := (scanArgs[i]).(*sql.NullInt32); ok {
				masterData[v.Name()] = z.Int32
				continue
			}

			masterData[v.Name()] = scanArgs[i]
		}

		finalRows = append(finalRows, masterData)
	}
	return finalRows, nil
}

func Execute(r *http.Request, query string, args ...any) error {
	if r != nil {
		r.PostForm.Add("auth_log", "T")
	}
	_, err := db.Exec(query, args...)
	return err
}

func NextSeq(sequence string) (int, error) {
	res, error := GetInt("select nextval($1)", sequence)
	return res, error
}

func GetRow(query string, args ...any) (map[string]any, error) {
	rows, err := GetAll(query, args...)
	if err != nil {
		return map[string]any{}, err
	}
	if len(rows) <= 0 {
		return map[string]any{}, sql.ErrNoRows
	}
	return rows[0], nil
}

func GetInt(query string, args ...any) (int, error) {
	row := db.QueryRow(query, args...)
	var res int
	err := row.Scan(&res)
	if err != nil {
		return 0, err
	}
	return res, nil
}

func GetString(query string, args ...any) (string, error) {
	row := db.QueryRow(query, args...)
	var res sql.NullString
	err := row.Scan(&res)
	if err != nil {
		return "", err
	}
	return res.String, nil
}

func GetFloat(query string, args ...any) (float64, error) {
	row := db.QueryRow(query, args...)
	var res float64
	err := row.Scan(&res)
	if err != nil {
		return 0, err
	}
	return res, nil
}

func GetColumnTypes(query string, args ...any) ([]map[string]any, error) {
	rows, err := db.Query(query, args...)

	dec := map[string]string{
		"INT4":      "INT",
		"BOOL":      "BOO",
		"VARCHAR":   "STR",
		"DATE":      "DAT",
		"TIMESTAMP": "DTI",
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	res := []map[string]any{}
	for _, ct := range columnTypes {
		res = append(res, map[string]any{
			"name":  ct.Name(),
			"title": ct.Name(),
			"type":  dec[ct.DatabaseTypeName()],
		})
	}
	return res, nil
}

func GetBool(query string, args ...any) (bool, error) {
	row := db.QueryRow(query, args...)
	var res bool
	err := row.Scan(&res)
	if err != nil {
		return false, err
	}
	return res, nil
}

func CreateNumber(query string, ano int, args ...any) (string, error) {
	if ano <= 0 {
		ano = time.Now().Year()
	}
	ano -= 2000

	numero := fmt.Sprintf("%d/0001", ano)
	paramSql := []any{fmt.Sprintf("%d/%%", ano)}
	paramSql = append(paramSql, args...)

	row := db.QueryRow(query, paramSql...)
	ultimo := ""
	err := row.Scan(&ultimo)
	if err != nil && err != sql.ErrNoRows {
		return "00/0000", err
	}

	if ultimo != "" {
		p := strings.Split(ultimo, "/")
		l, err := strconv.Atoi(p[1])
		if err != nil {
			return "00/0000", err
		}
		numero = fmt.Sprintf("%d/%04d", ano, l+1)
	}

	return numero, nil
}

func Int(field any) int {
	i, ok := field.(int64)
	if ok {
		return int(i)
	}

	s := Str(field)
	if s != "" {
		i, err := strconv.Atoi(s)
		if err == nil {
			return i
		}
	}

	return 0
}

func Bool(field any) bool {
	b, ok := field.(bool)
	if ok {
		return b
	}
	return false
}

func Str(field any) string {
	s, ok := field.(string)
	if ok {
		return s
	}
	return ""
}

func Float64(field any) float64 {
	f, ok := field.(float64)
	if ok {
		return f
	}

	i, ok := field.(int64)
	if ok {
		return float64(i)
	}

	s := Str(field)
	if s != "" {
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return f
		}
	}

	return 0
}

func NullString(d string) sql.NullString {
	var v sql.NullString
	if d == "" {
		v.Valid = false
	} else {
		v.Valid = true
		v.String = d
	}
	return v
}

func NullInt(d int) sql.NullInt64 {
	var v sql.NullInt64
	if d == 0 {
		v.Valid = false
	} else {
		v.Valid = true
		v.Int64 = int64(d)
	}
	return v
}

// Sagu

func CheckPermission(atividade_id int, responsavel_id int, tipo_permissao string) bool {
	qtd, err := GetInt(`select count(*) from fin.atividades a 
	where a.id=$1 and (a.responsavel_id=$2 or a.id in (select p.atividade_id from fin.permissoes p where p.usuario_id=$2 and p.tipo_permissao_id=$3))`,
		atividade_id, responsavel_id, tipo_permissao)

	if err != nil {
		return false
	}

	return (qtd == 1)
}

func GetVar(embrapa_id int, chave string) (string, error) {
	valor, err := GetString("select valor from sis.variaveis where embrapa_id=$1 and nome=$2", embrapa_id, chave)
	if err != nil {
		return "", err
	}
	return valor, nil
}

func SendAvisoGrupo(r *http.Request, grupo_id string, mensagem string) error {
	return nil
	/*
			embrapa_id, err := strconv.Atoi(r.PostFormValue("auth_embrapa"))
			if err != nil {
				embrapa_id = 0
			}

			usuario_id, err := strconv.Atoi(r.PostFormValue("auth_user"))
			if err != nil {
				usuario_id = 0
			}

			err = Execute(r, `insert into usr.avisos (de_id, para_id, embrapa_id, mensagem, disponivel)
		(select $1, a.usuario_id, $2, $3, now() from usr.usuarios_grupos a where a.grupo_id=$4 and a.embrapa_id=$2)`, usuario_id, embrapa_id, mensagem, grupo_id)
			return err
	*/
}
