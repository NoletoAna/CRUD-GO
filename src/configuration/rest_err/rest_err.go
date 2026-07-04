package rest_err

import "net/http"

//Struct são estruturas que agrupam dados. Equivalente às "classes" no C#
//A principal diferença, é que Structs não trabalham com herança

//o campo `json:""` é uma struct tag, o pacote de serialização do json usa essas tags para saber como converter a struct em JSON e vice-versa
type RestErr struct {
	Message string   `json:"message"`
	Err     string   `json:"error"`
	Code    int      `json:"code"`
	Causes  []Causes `json:"causes"`
}

type Causes struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

//Isso é um método: uma função que "pertence" ao tipo RestErr
//Ou seja: "Toda vez que alguém tratar um RestErr como um erro e chamar Error(), devolva a mensagem."
func (r *RestErr) Error() string {
	return r.Message
}

// Declaração de uma função que recebe 4 parâmetros
//message, err string significa um agrupamento de mesmo tipo, não precisando passar o "string" diretamente para o message

//PONTEIROS
//Com ponteiro: pega o endereço da struct, então altera a própria struct original.
//Sem ponteiro: trabalha com uma cópia da struct. As alterações ficam apenas nessa cópia e, quando ela não é mais usada, ela é descartada.

//*RestErr significa: "Essa função vai devolver um ponteiro para um RestErr."
func NewRestErr(message, err string, code int, causes []Causes) *RestErr {
	//cria a struct, mas não retorna ela, retorna o endereço dela
	return &RestErr{
		Message: message,
		Err:     err,
		Code:    code,
		Causes:  causes,
	}
}

func NewBadRequestError(message string) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "bad request",
		Code:    http.StatusBadRequest,
	}
}

func NewBadRequestValidationError(message string, causes []Causes) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "bad request",
		Code:    http.StatusBadRequest,
		Causes:  causes,
	}
}

func NewInternalServerError(message string) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "internal server error",
		Code:    http.StatusInternalServerError,
	}
}

func NewNotFoundError(message string) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "not_found",
		Code:    http.StatusNotFound,
	}
}

func NewForbiddenError(message string) *RestErr {
	return &RestErr{
		Message: message,
		Err:     "forbidden",
		Code:    http.StatusForbidden,
	}
}
