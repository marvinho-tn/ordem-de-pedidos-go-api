package shared

var ErrorMessages = map[int]string{
	400001: "o request não pode ser nulo ou vazio.",
	422002: "o nome não pode ser nulo ou vazio.",
	422003: "o email não pode ser nulo ou vazio.",
	422004: "é preciso inserir um email válido.",
	422005: "já existe um usuário com esse email.",
	422006: "a senha não pode ser nulo ou vazio.",
	422007: "a senha deve conter um caracter maiúsculo, um minúsculo, um número, um especial e no mínimo 8 dígitos.",
	422008: "user id não pode ser nulo.",
	422009: "user id é inválido.",
	422010: "o valor total não pode ser menor que zero.",
	422011: "id não pode ser nulo.",
	422012: "id é inválido.",
	404001: "user id não encontrado.",
	404002: "user email não encontrado.",
	404003: "id não encontrado.",
}

type ValidationResult struct {
	Field   string `json:"field"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewValidationResult(code int, field string) ValidationResult {
	msg, ok := ErrorMessages[code]
	if !ok {
		msg = "erro desconhecido"
	}
	return ValidationResult{
		Field:   field,
		Code:    code,
		Message: msg,
	}
}

type ValidationResultList struct {
	Validations []ValidationResult `json:"validations"`
	Result      interface{}        `json:"result,omitempty"`
}

func NewValidationResultList() *ValidationResultList {
	return &ValidationResultList{
		Validations: []ValidationResult{},
	}
}

func (v *ValidationResultList) AddError(field string, code int) {
	v.Validations = append(v.Validations, NewValidationResult(code, field))
}

func (v *ValidationResultList) IsValid() bool {
	return len(v.Validations) == 0
}

func (v *ValidationResultList) SetResult(result interface{}) {
	v.Result = result
}

func (v *ValidationResultList) GetHTTPStatus() int {
	if v.IsValid() {
		return 200
	}

	codes := []int{}
	for _, val := range v.Validations {
		codePrefix := val.Code / 1000
		codes = append(codes, codePrefix)
	}

	for _, c := range codes {
		if c == 404 {
			return 404
		}
	}

	all422 := true
	for _, c := range codes {
		if c != 422 {
			all422 = false
			break
		}
	}
	if all422 {
		return 422
	}

	return codes[0]
}
