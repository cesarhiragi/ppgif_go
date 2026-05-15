package caplat

import (
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"os"
	"sort"
	"strings"
	"time"

	"golang.org/x/net/html/charset"
	"sagu.hiragi.com/internal/tau/db"
)

func getDateTime(d string, t string) sql.NullTime {
	raw := d + t

	result, err := time.Parse(
		"02012006150405",
		raw,
	)
	if err != nil {
		t := sql.NullTime{
			Valid: false,
		}
		return t
	}

	return sql.NullTime{
		Valid: true,
		Time:  result,
	}
}

func getDate(d string) sql.NullTime {
	result, err := time.Parse(
		"02012006",
		d,
	)
	if err != nil {
		t := sql.NullTime{
			Valid: false,
		}
		return t
	}

	return sql.NullTime{
		Valid: true,
		Time:  result,
	}
}

func getBoolean(d string) sql.NullBool {
	switch d {
	case "NAO":
		return sql.NullBool{
			Valid: true,
			Bool:  false,
		}
	case "SIM":
		return sql.NullBool{
			Valid: true,
			Bool:  true,
		}
	}

	return sql.NullBool{
		Valid: false,
	}
}

func getAutores(autores []*XMLNode) string {
	lista := []string{}

	for _, autor := range autores {
		ordem := autor.Attrs["ORDEM-DE-AUTORIA"]
		citacao := autor.Attrs["NOME-PARA-CITACAO"]
		ordem_fix := strings.Repeat("0", 5-len(ordem)) + ordem
		lista = append(lista, ordem_fix+"||"+citacao)
	}
	sort.Strings(lista)

	resultado := ""
	for _, texto := range lista {
		p := strings.SplitN(texto, "||", 2)
		if resultado != "" {
			resultado += " ; "
		}
		a := strings.SplitN(p[1], ";", 2)
		resultado += a[0]
	}

	return resultado
}

func getReferencia(mascara string, dados map[string]string) string {
	result := mascara

	for key, value := range dados {
		placeholder := "{" + key + "}"
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}

func Capturar(usuario_id int, arquivo string) error {

	file, err := os.Open("curriculo_original.xml")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	decoder := xml.NewDecoder(file)
	decoder.CharsetReader = charset.NewReaderLabel

	root, err := ParseXML(decoder)
	if err != nil {
		panic(err)
	}

	qtd, err := db.GetInt("select count(*) from ltt.curriculos where id=$1", usuario_id)
	if err != nil {
		return errors.New("Erro ao verificar se o usuário está cadastrado.")
	}
	if qtd == 0 {
		err = db.Execute(nil, "insert into ltt.curriculos (id) values ($1)", usuario_id)
		if err != nil {
			return errors.New("Erro ao cadastrar o usuário.")
		}
	}

	identificador := root.Attrs["NUMERO-IDENTIFICADOR"]
	atualizacao := getDateTime(root.Attrs["DATA-ATUALIZACAO"], root.Attrs["HORA-ATUALIZACAO"])

	gerais := root.Get("DADOS-GERAIS")
	nome := gerais.Attrs["NOME-COMPLETO"]
	citacoes := gerais.Attrs["NOME-EM-CITACOES-BIBLIOGRAFICAS"]
	orcid := gerais.Attrs["ORCID-ID"]
	nacionalidade := gerais.Attrs["NACIONALIDADE"]
	nacionalidade_pais := gerais.Attrs["PAIS-DE-NACIONALIDADE"]
	nacionalidade_pais_sigla := gerais.Attrs["SIGLA-PAIS-NACIONALIDADE"]
	nascimento_pais := gerais.Attrs["PAIS-DE-NASCIMENTO"]
	nascimento_uf := gerais.Attrs["UF-NASCIMENTO"]
	nascimento_cidade := gerais.Attrs["CIDADE-NASCIMENTO"]
	falecimento := getDate(gerais.Attrs["DATA-DE-FALECIMENTO"])
	permissao_divulgar := getBoolean(gerais.Attrs["PERMISSAO-DE-DIVULGACAO"])
	resumo := gerais.Get("RESUMO-CV").Attrs["TEXTO-RESUMO-CV-RH"]
	resumo_ingles := gerais.Get("RESUMO-CV").Attrs["TEXTO-RESUMO-CV-RH-EN"]

	fmt.Println(nascimento_uf)

	err = db.Execute(nil, "update ltt.curriculos set identificador=$1, atualizacao=$2, nome=$3, citacoes=$4, orcid=$5, nacionalidade=$6, nacionalidade_pais=$7, nacionalidade_pais_sigla=$8, nascimento_pais=$9, nascimento_uf=$10, nascimento_cidade=$11, falecimento=$12, permissao_divulgar=$13, resumo=$14, resumo_ingles=$15 where id=$16",
		identificador, atualizacao, nome, citacoes, orcid, nacionalidade, nacionalidade_pais, nacionalidade_pais_sigla, nascimento_pais, nascimento_uf, nascimento_cidade, falecimento, permissao_divulgar, resumo, resumo_ingles, usuario_id)

	// pega as produções e insere no banco de dados
	tipos, err := db.GetAll("select t.id, t.nome_tag, t.dados_basicos_tag, t.detalhes_tag, t.ano, t.titulo, t.mascara from ltt.tipos_producao t order by t.id")
	if err != nil {
		return errors.New("Erro ao obter os tipos de produção.")
	}

	err = db.Execute(nil, "update ltt.producoes set apagar=true where curriculo_id=$1", usuario_id)
	if err != nil {
		return errors.New("Erro ao marcar as produções para exclusão.")
	}

	for _, tipo := range tipos {
		tipo_producao_id := db.Int(tipo["id"])
		nome_tag := db.Str(tipo["nome_tag"])
		dados_basicos_tag := db.Str(tipo["dados_basicos_tag"])
		detalhes_tag := db.Str(tipo["detalhes_tag"])
		ano_attr := db.Str(tipo["ano"])
		titulo_attr := db.Str(tipo["titulo"])
		mascara := db.Str(tipo["mascara"])

		producoes := root.FindAll(nome_tag)
		for _, producao := range producoes {
			dados_basicos := producao.Get(dados_basicos_tag)
			detalhes := producao.Get(detalhes_tag)
			fmt.Println(nome_tag)

			dados := maps.Clone(dados_basicos.Attrs)
			if detalhes.Attrs != nil {
				maps.Copy(dados, detalhes.Attrs)
			}

			sequencia := producao.Attrs["SEQUENCIA-PRODUCAO"]
			ano := dados[ano_attr]
			titulo_attr := dados[titulo_attr]
			chave := ano + "/" + titulo_attr
			dados["AUTORES"] = getAutores(producao.FindAll("AUTORES"))

			referencia := getReferencia(mascara, dados)

			jsonBytes, err := json.Marshal(dados)
			if err != nil {
				panic(err)
			}
			json := string(jsonBytes)

			producao_id, err := db.GetInt("select id from ltt.producoes where curriculo_id=$1 and tipo_producao_id=$2 and chave=md5($3)", usuario_id, tipo_producao_id, chave)
			if err != nil && err != sql.ErrNoRows {
				return errors.New("Erro ao verificar se a produção já existe.")
			}

			// Nova produção
			if producao_id == 0 {
				producao_id, err = db.NextSeq("ltt.producoes_id_seq")
				if err != nil {
					return errors.New("Erro ao obter o próximo ID para a produção.")
				}
				err = db.Execute(nil, "insert into ltt.producoes (id, curriculo_id, sequencia, tipo_producao_id, ano, titulo, referencia, campos, chave, apagar) values ($1, $2, $3, $4, $5, $6, $7, $8, md5($9), false)", producao_id, usuario_id, sequencia, tipo_producao_id, ano, titulo_attr, referencia, json, chave)
				if err != nil {
					return errors.New("Erro ao inserir a produção no banco de dados.")
				}
			} else {
				err = db.Execute(nil, "update ltt.producoes set sequencia=$1, tipo_producao_id=$2, ano=$3, titulo=$4, referencia=$5, campos=$6, chave=md5($7), apagar=false where id=$8", sequencia, tipo_producao_id, ano, titulo_attr, referencia, json, chave, producao_id)
				if err != nil {
					return errors.New("Erro ao atualizar a produção no banco de dados.")
				}
			}
		}
	}

	err = db.Execute(nil, "delete from ltt.producoes where curriculo_id=$1 and apagar=true", usuario_id)
	if err != nil {
		return errors.New("Erro ao apagar as antigas produções.")
	}

	return nil
}
