// 이 파일은 "모듈(module)"을 정의합니다.
// 모듈 = 하나의 Go 프로젝트 단위. 다른 언어의 package.json / pom.xml 과 비슷합니다.
//
// 첫 줄 module 뒤의 이름이 이 프로젝트의 고유 이름(import 경로의 뿌리)입니다.
// go 줄은 "이 코드가 최소 Go 몇 버전을 기대하는지"를 적습니다.
//
// 이 examples 폴더 안의 각 하위 폴더(01-hello, 02-types ...)는
// 각각 독립적으로 실행되는 작은 프로그램입니다.
// 실행: 이 examples 폴더에서  ->  go run ./01-hello
module goplayground/examples

go 1.23
