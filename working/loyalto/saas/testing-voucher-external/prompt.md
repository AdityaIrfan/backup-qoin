jadi, aku adalah QA. Aku mau test API pakai curl aja dulu.
base API nya ada di file middleware.json, jika kamu liat disitu ada 2 file yaitu API IN dan API OUT. Di request API IN ada "Data" yang akan diisi berdasarkan breakdown yang aku jelasin dibawah berdasarkan "Action". Di response API Out pun ada "Result" yang merepresentasikan result dari response. Jadi sistemnya gini. API IN dulu, di response API IN itu kan ada "TicketId" yang nantinya akan dipakai lagi buat request API OUT. 

Actions:
- BUY
    - {{Action}} = "buy-voucher"
    - request yang akan ditaruh di "Data" pada API IN ada di file buy.json

Buatin satu file hasil dari test tersebut berdasarkan actionnya, contohnya buy-test_result.md