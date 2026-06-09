SELECT setval('employee_id_seq', (SELECT MAX(id) FROM t_employee));
SELECT setval('project_id_seq', (SELECT MAX(id) FROM t_project));
SELECT setval('role_id_seq', (SELECT MAX(id) FROM t_role));
SELECT setval('relation_id_seq', (SELECT MAX(id) FROM t_relation));
