package internal

const MaxLexemeSize = 9 // DriedXMLDecl or CDStart

const DriedXMLDecl = "<?drxml?>"
const DriedXMLDeclLength = len(DriedXMLDecl)

const CommentStart = "<!--"
const CommentStartLength = len(CommentStart)

const CommentEnd = "-->"
const CommentEndLength = len(CommentEnd)

const StartElement = "<"
const StartElementLength = len(StartElement)

const EndElement = "</"
const EndElementLength = len(EndElement)

const StartElementEnd = ">"
const StartElementEndLength = len(StartElementEnd)

const EmptyElementEnd = "/>"
const EmptyElementEndLength = len(EmptyElementEnd)

const MaxTokenSize = 1000
