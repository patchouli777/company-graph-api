SELECT setval('employee_id_seq', (SELECT MAX(id) FROM employee));
SELECT setval('project_id_seq', (SELECT MAX(id) FROM project));
SELECT setval('role_id_seq', (SELECT MAX(id) FROM role));
SELECT setval('relation_id_seq', (SELECT MAX(id) FROM relation));
