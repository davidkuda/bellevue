begin;

set role developer;

alter table users drop column auto_create_invoice;

commit;
