package services

import (
    "bytes"
    "encoding/json"
    "io/ioutil"
    "log"
    "net/http"
)

func GetAIResponse(question string) string {
   
    requestBody, err := json.Marshal(map[string]string{"question": question})
    if err != nil {
        log.Println("Erreur lors de la création du corps de la requête:", err)
        return "Je ne peux pas répondre pour l'instant."
    }


    resp, err := http.Post("http://localhost:5000/rag", "application/json", bytes.NewBuffer(requestBody))
    if err != nil {
        log.Println("Erreur API Python:", err)
        return "Je ne peux pas répondre pour l'instant."
    }
    defer resp.Body.Close()

   
    body, err := ioutil.ReadAll(resp.Body)
    if err != nil {
        log.Println("Erreur lors de la lecture de la réponse:", err)
        return "Je ne peux pas répondre pour l'instant."
    }

   
    var responseBody map[string]interface{}
    if err := json.Unmarshal(body, &responseBody); err != nil {
        log.Println("Erreur lors de l'analyse de la réponse:", err)
        return "Je ne peux pas répondre pour l'instant."
    }

    
    if answer, ok := responseBody["answer"].(string); ok {
        return answer
    }

    log.Println("Réponse inattendue de l'API:", responseBody)
    return "Je ne peux pas répondre pour l'instant."
}