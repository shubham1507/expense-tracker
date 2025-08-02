cd expense-tracker

go build -o expense-tracker

./expense-tracker add --description "Lunch" --amount 20
./expense-tracker list
./expense-tracker update --id 1 --description "Brunch" --amount 25
./expense-tracker delete --id 1
./expense-tracker summary
./expense-tracker summary --month 8
