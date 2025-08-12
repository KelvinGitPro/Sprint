package sprint

func ToCapitalCase(s string) string {
    result := ""
    newWord := true // flag to know if we're at the start of a word

    for _, r := range s {
        if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
            if newWord { // first character of the word
                if r >= 'a' && r <= 'z' { // lowercase → uppercase
                    r -= 'a' - 'A'
                }
                newWord = false
            } else { // not first character → lowercase
                if r >= 'A' && r <= 'Z' { // uppercase → lowercase
                    r += 'a' - 'A'
                }
            }
        } else {
            newWord = true // non-alphanumeric means next char starts a new word
        }
        result += string(r)
    }
    return result
}
