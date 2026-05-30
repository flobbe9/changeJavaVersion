module changeJavaVersion

go 1.26.2

require golang.org/x/sys v0.45.0

require stringUtils v0.0.1-SNAPSHOT
replace stringUtils => ./stringUtils

require utils v0.0.1-SNAPSHOT
replace utils => ./utils