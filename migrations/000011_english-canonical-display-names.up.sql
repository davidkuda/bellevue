begin;

set role developer;

-- Display names are English fallbacks. The UI translates the stable codes.
update products set name = 'Weekend Course' where code = 'course/weekend';
update products set name = '8th Karmapa Course' where code = 'course/8thkarmapa';
update products set name = 'Food (Allowance)' where code = 'food';
update products set name = 'Overnight Stay (Karma Yoga)' where code = 'stay/karmayoga';

update financial_accounts set view_name = 'Food' where code = 3000;
update financial_accounts set view_name = 'Coffee' where code = 3002;
update financial_accounts set view_name = 'Kiosk' where code = 3201;
update financial_accounts set view_name = 'Events' where code = 3400;
update financial_accounts set view_name = 'Sauna' where code = 3109;
update financial_accounts set view_name = 'Donations' where code = 3410;
update financial_accounts set view_name = 'Overnight stays' where code = 3104;

commit;
