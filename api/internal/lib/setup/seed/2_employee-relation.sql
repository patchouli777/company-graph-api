INSERT INTO
    t_employee_relation (id_employee_from, id_employee_to, id_relation, id_project)
VALUES
    (1, 2, 1, 1),  -- Alice Johnson is Colleague with Bob Smith on Website Redesign
    (1, 3, 3, 2),  -- Alice Johnson is Mentor to Carol Williams on Mobile App Development
    (2, 1, 4, 1),  -- Bob Smith is Mentee to Alice Johnson on Website Redesign
    (2, 4, 1, 3),  -- Bob Smith is Colleague with David Brown on Database Migration
    (3, 5, 6, 2),  -- Carol Williams is Team Member with Eva Martinez on Mobile App Development
    (4, 6, 1, 5),  -- David Brown is Colleague with Frank Garcia on Cloud Infrastructure
    (5, 7, 2, 1),  -- Eva Martinez has Manager Grace Lee on Website Redesign
    (7, 5, 7, 1),  -- Grace Lee has Eva Martinez as Reports To on Website Redesign
    (6, 8, 6, 4),  -- Frank Garcia is Team Member with Henry Wilson on API Integration
    (8, 3, 1, 4),  -- Henry Wilson is Colleague with Carol Williams on API Integration
    (1, 7, 1, 1),  -- Alice Johnson is Colleague with Grace Lee on Website Redesign
    (3, 4, 6, 3),  -- Carol Williams is Team Member with David Brown on Database Migration
    (2, 5, 5, 2),  -- Bob Smith is Friend with Eva Martinez on Mobile App Development
    (4, 8, 6, 5),  -- David Brown is Team Member with Henry Wilson on Cloud Infrastructure
    (1, 6, 1, 2); -- Alice Johnson is Colleague with Frank Garcia on Mobile App Development
