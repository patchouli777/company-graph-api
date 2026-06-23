INSERT INTO
    t_employee_project (id_employee, id_project, id_role)
VALUES
    (1, 1, 2), -- Alice Johnson is Senior Developer on Website Redesign
    (1, 2, 1), -- Alice Johnson is Developer on Mobile App Development
    (2, 1, 1), -- Bob Smith is Developer on Website Redesign
    (2, 3, 3), -- Bob Smith is Lead Developer on Database Migration
    (3, 2, 2), -- Carol Williams is Senior Developer on Mobile App Development
    (3, 4, 1), -- Carol Williams is Developer on API Integration
    (4, 3, 2), -- David Brown is Senior Developer on Database Migration
    (4, 5, 7), -- David Brown is DevOps Engineer on Cloud Infrastructure
    (5, 1, 5), -- Eva Martinez is Designer on Website Redesign
    (5, 2, 5), -- Eva Martinez is Designer on Mobile App Development
    (6, 2, 6), -- Frank Garcia is QA Engineer on Mobile App Development
    (6, 4, 6), -- Frank Garcia is QA Engineer on API Integration
    (7, 1, 4), -- Grace Lee is Project Manager on Website Redesign
    (7, 5, 4), -- Grace Lee is Project Manager on Cloud Infrastructure
    (8, 4, 3), -- Henry Wilson is Lead Developer on API Integration
    (8, 5, 2); -- Henry Wilson is Senior Developer on Cloud Infrastructure

-- Mobile App Development - 1, 3, 5, 6
-- Website Redesign - 1, 2, 5, 6
-- Database Migration - 2, 4
-- Cloud Infrastructure - 4, 7, 8
-- API Integration - 3, 6, 8
