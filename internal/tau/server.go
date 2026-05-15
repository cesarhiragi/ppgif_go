package tau

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"sagu.hiragi.com/configs"
	"sagu.hiragi.com/internal/tau/db"
)

var mux = http.NewServeMux()

func authenticate(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
	w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization")

	if r.Method == "OPTIONS" {
		// Retorna false para não fazer nenhum processamento.
		return false
	}

	url := r.URL.String()
	path := strings.Split(url, "/")
	l := len(path)

	rules := ""

	url = ""
	for i := 1; i < l; i++ {
		if rules != "" {
			rules += ","
		}

		url += path[i]

		if i < l-1 {
			rules += "'" + url + "/*'"
		} else {
			action := strings.Split(url, ".")
			if len(action) == 2 {
				rules += "'" + action[0] + ".*', "
				rules += "'" + url + "'"

			} else {
				w.Write([]byte("{\"result\": \"400\", \"data\": \"Formato de requisição inválido.\"}"))
				return false
			}
		}
		url += "/"
	}

	token := r.Header.Get("Authorization")
	// Se não informou o token, verifica se o endpoint é público
	if token == "" {
		qtd, _ := db.GetInt("select count(*) as qtd from usr.permissoes p where p.regra in (" + rules + ") and p.grupo_id='PUB'")
		if qtd <= 0 {
			w.Write([]byte("{\"result\": \"403\", \"data\": \"Acesso negado - Endpoint privado.\"}"))
			return false
		}
		return true
	}

	p := strings.Split(token, " ")
	if len(p) != 2 {
		w.Write([]byte("{\"result\": \"403\", \"data\": \"Acesso negado - Formato do Token inválido.\"}"))
		return false
	}
	token = p[1]

	p = strings.Split(token, "@")
	if len(p) != 3 {
		w.Write([]byte("{\"result\": \"403\", \"data\": \"Acesso negado - Formato interno do Token inválido.\"}"))
		return false
	}
	user := p[1]
	admin := p[2]

	qtd, _ := db.GetInt(`select count(*) as qtd from usr.permissoes p where 
		  p.regra in (`+rules+`) and        
          ( 
		    p.grupo_id = 'PUB' or
		    p.grupo_id in (
              select grupo_id from usr.usuarios_grupos a
              inner join usr.usuarios u on u.id = a.usuario_id
              where u.token=$1
            )
		  )`, token)
	if qtd <= 0 {
		w.Write([]byte("{\"result\": \"403\", \"data\": \"Acesso negado - Usuário sem permissão.\"}"))
		return false
	}

	r.ParseMultipartForm(32 << 20) // Até 32 MB

	r.PostForm.Add("auth_user", user)
	r.PostForm.Add("auth_admin", admin)

	return true
}

func GetIP(r *http.Request) string {
	IPAddress := r.Header.Get("X-Real-Ip")
	if IPAddress == "" {
		IPAddress = r.Header.Get("X-Forwarded-For")
	}
	if IPAddress == "" {
		IPAddress = r.RemoteAddr
	}
	return IPAddress
}

func Handle(pattern string, handler func(http.ResponseWriter, *http.Request) error) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if authenticate(w, r) {
			err := handler(w, r)

			// Grava o erro
			if err != nil {
				db := db.GetDB()

				post, _ := json.Marshal(r.PostForm)
				db.Exec("insert into usr.erros (usuario_id, admin_id, rota, post, detalhes, ip) values ($1, $2, $3, $4, $5, $6)", PInt(r, "auth_user"), PInt(r, "auth_admin"), r.URL.String(), string(post), err.Error(), GetIP(r))
			}

			// Rodou pelo menos um tau.Execute faz o log
			if r.PostFormValue("auth_log") == "T" {
				post, _ := json.Marshal(r.PostForm)
				ip := GetIP(r)

				db := db.GetDB()
				db.Exec("insert into usr.logs (usuario_id, admin_id, rota, post, ip) values ($1, $2, $3, $4, $5)", r.PostFormValue("auth_user"), r.PostFormValue("auth_admin"), r.URL.String(), string(post), ip)
			}
		}
	})
}

func notFound(w http.ResponseWriter, r *http.Request) error {
	w.Write([]byte("{\"result\": \"404\", \"data\": \"Rota não encontrada(" + r.URL.Path + ").\"}"))
	return errors.New("NOT FOUND")
}

// Inicia o servidor, além disso, quando é enviado um signal para terminar a aplicação finaliza o que falta ser finalizado e não recebe mais conexões.
func RunServer() {
	addr := configs.GetAPI().Server
	url := strings.Split(addr, ":")

	if len(url) != 2 {
		log.Fatal("Endereço para subir o servidor inválido.")
		return
	}

	Handle("/", notFound)

	srv := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// Inicia servidor em goroutine
	go func() {
		Console(true, "Servidor iniciado.")
		err := srv.ListenAndServe()

		if err != nil && err != http.ErrServerClosed {
			Console(true, fmt.Sprintf("Erro ao iniciar servidor: %v", err))
		}
	}()

	// Captura sinais do sistema
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit
	Console(true, "Recebido sinal de desligamento.")

	// Timeout para finalizar requisições ativas
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		Console(false, fmt.Sprintf("Erro no shutdown gracioso: %v", err))
	} else {
		Console(true, "Servidor encerrado corretamente.")
	}
}

// Parâmetros vindo do POST

func PInt(r *http.Request, field string) int {
	v, err := strconv.Atoi(r.PostFormValue(field))
	if err != nil {
		return 0
	}
	return v
}

func PFloat(r *http.Request, field string) float64 {
	v, err := strconv.ParseFloat(r.PostFormValue(field), 64)
	if err != nil {
		return 0
	}
	return v
}

func PStr(r *http.Request, field string) string {
	return r.PostFormValue(field)
}

func PBoo(r *http.Request, field string) bool {
	value := r.PostFormValue(field)
	return value == "true" || value == "t" || value == "1"
}

func PSliceStr(r *http.Request, field string) []string {
	values := []string{}
	json.Unmarshal([]byte(r.PostFormValue(field)), &values)
	return values
}

func PSliceInt(r *http.Request, field string) []int {
	valuesAny := []any{}
	json.Unmarshal([]byte(r.PostFormValue(field)), &valuesAny)

	values := []int{}
	for _, val := range valuesAny {
		switch v := val.(type) {
		case string:
			if intValue, err := strconv.Atoi(v); err == nil {
				values = append(values, intValue)
			} else {
				values = append(values, 0)
			}
		case int:
			values = append(values, val.(int))
		default:
			values = append(values, 0)
		}
	}

	return values
}

func PSliceMap(r *http.Request, field string) []map[string]any {
	values := []map[string]any{}
	json.Unmarshal([]byte(r.PostFormValue(field)), &values)
	return values
}

func PMapStr(r *http.Request, field string) map[string]string {
	values := map[string]string{}
	json.Unmarshal([]byte(r.PostFormValue(field)), &values)
	return values
}

func PStrNull(r *http.Request, field string) sql.NullString {
	var value sql.NullString
	value.String = r.PostFormValue(field)
	value.Valid = value.String != ""
	return value
}

// Sagu

func FmtSeq(numero string) string {
	p := strings.Split(numero, ".")

	if len(p) == 2 {
		return p[1] + "/" + p[0]
	}

	return numero
}

/*
func estornoAlmoxarifado(embrapa_id int, mes int) (int, error) {
	atividade_id, err := db.GetInt(`select a.id from sis.variaveis v
inner join fin.atividades a on (a.numero=v.valor and a.embrapa_id=v.embrapa_id)
where v.nome='ESTORNO_ALMOXARIFADO' and v.embrapa_id=$1`, embrapa_id)
}
*/
