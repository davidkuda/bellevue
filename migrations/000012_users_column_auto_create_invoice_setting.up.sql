begin;

set role developer;

alter table users
 add column auto_create_invoice boolean
            not null
            default false;

commit;
