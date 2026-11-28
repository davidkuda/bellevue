begin;

set role developer;

update products set name = 'Kurs (Wochenende)' where code = 'course/weekend';
update products set name = 'Kurs (8. Karmapa)' where code = 'course/8thkarmapa';
update products set name = 'Essen (Freibetrag)' where code = 'food';
update products set name = 'Übernachtung (Karmayoga)' where code = 'stay/karmayoga';

update financial_accounts set view_name = 'Essen' where code = 3000;
update financial_accounts set view_name = 'Kaffee' where code = 3002;
update financial_accounts set view_name = 'Kiosk' where code = 3201;
update financial_accounts set view_name = 'Vorträge' where code = 3400;
update financial_accounts set view_name = 'Sauna' where code = 3109;
update financial_accounts set view_name = 'Spenden' where code = 3410;
update financial_accounts set view_name = 'Übernachtung' where code = 3104;

commit;
