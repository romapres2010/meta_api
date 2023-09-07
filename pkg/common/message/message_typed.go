package message

const MES_MESSAGE_NOT_FOUND = "MESSAGE_NOT_FOUND"
const MES_VALIDATOR_COMMON_ERROR = "VALIDATOR_COMMON_ERROR"

//const MES_FIELD_CALCULATION_COMMON_ERROR = "FIELD_CALCULATION_COMMON_ERROR"
//const MES_ENTITY_CALCULATION_COMMON_ERROR = "ENTITY_CALCULATION_COMMON_ERROR"
const MES_VALIDATE_COMMON_ERROR = "VALIDATE_COMMON_ERROR"

//const MES_DS_VALIDATE_COMMON_ERROR = "DS_VALIDATE_COMMON_ERROR"
//const MES_DS_VALIDATOR_COMMON_ERROR = "DS_VALIDATOR_COMMON_ERROR"

//const MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR = "REFERENCE_DOES_NOT_EXISTS"
//const MES_API_DUPLICATE_VALUE_ON_KEY_ERROR = "DUPLICATE_VALUE_ON_KEY"
//const MES_API_MISMATCH_VALUE_ON_KEY_ERROR = "MISMATCH_VALUE_ON_KEY"
//const MES_API_NO_DATA_FOUND_ON_KEY_ERROR = "NO_DATA_FOUND_ON_KEY"
//const MES_API_NO_DATA_FOUND_ERROR = "NO_DATA_FOUND"

// Типизированные сообщения
var globalTypedMessages = map[string]Message{
    MES_MESSAGE_NOT_FOUND:      {0, 0, MESSAGE_ERROR, MES_MESSAGE_NOT_FOUND, "Message with code '%s' was not found: [args='%s']", nil, nil, nil},
    MES_VALIDATOR_COMMON_ERROR: {0, 0, MESSAGE_CRITICAL, MES_VALIDATOR_COMMON_ERROR, "Entity '%s' - common validator error: [error='%s']", nil, nil, nil},
    MES_VALIDATE_COMMON_ERROR:  {0, 0, MESSAGE_CRITICAL, MES_VALIDATE_COMMON_ERROR, "Entity '%s' field '%s'-  has validation error : [Namespace='%s', Tag='%s', Type='%s', Value='%v', Param='%s', 'mess='%s']", nil, nil, nil},

    //MES_FIELD_CALCULATION_COMMON_ERROR:  {0, 0, MESSAGE_CRITICAL, MES_FIELD_CALCULATION_COMMON_ERROR, "Entity '%s' field '%s' Expression ['%s'] - calculation error: [error='%s']", nil, nil, nil},
    //MES_ENTITY_CALCULATION_COMMON_ERROR: {0, 0, MESSAGE_CRITICAL, MES_ENTITY_CALCULATION_COMMON_ERROR, "Entity '%s' - calculation error: [error='%s']", nil, nil, nil},

    //MES_DS_VALIDATOR_COMMON_ERROR: {0, 0, MESSAGE_CRITICAL, MES_DS_VALIDATOR_COMMON_ERROR, "Dataset '%s' object [code='%s', fromDate='%s', toDate='%s'] common validator error: [error='%s']", nil, nil, nil},
    //MES_DS_VALIDATE_COMMON_ERROR:  {0, 0, MESSAGE_CRITICAL, MES_DS_VALIDATE_COMMON_ERROR, "Dataset '%s' object [code='%s', fromDate='%s', toDate='%s'] has validation error in field '%s': [Namespace='%s', Tag='%s', Type='%s', Value='%v', Param='%s', 'mess='%s']", nil, nil, nil},

    //MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR: {0, 0, MESSAGE_CRITICAL, MES_API_REFERENCE_DOES_NOT_EXISTS_ERROR, "Entity '%s' Reference '%s'['%s'] - Reference entity '%s' with key '%s'['%s']=['%s'] does not exists", nil, nil, nil},
    //MES_API_DUPLICATE_VALUE_ON_KEY_ERROR:    {0, 0, MESSAGE_CRITICAL, MES_API_DUPLICATE_VALUE_ON_KEY_ERROR, "Entity '%s' Key '%s' - duplicate value", nil, nil, nil},
    //MES_API_NO_DATA_FOUND_ON_KEY_ERROR:      {0, 0, MESSAGE_CRITICAL, MES_API_NO_DATA_FOUND_ON_KEY_ERROR, "Entity '%s' Key '%s' - no data found", nil, nil, nil},
    //MES_API_MISMATCH_VALUE_ON_KEY_ERROR:     {0, 0, MESSAGE_CRITICAL, MES_API_MISMATCH_VALUE_ON_KEY_ERROR, "Entity '%s' Key '%s' - mismatch value with Key '%s'", nil, nil, nil},
    //MES_API_NO_DATA_FOUND_ERROR:             {0, 0, MESSAGE_CRITICAL, MES_API_NO_DATA_FOUND_ERROR, "Entity '%s' Key '%s'['%s']=['%s'] - no data found", nil, nil, nil},
}
