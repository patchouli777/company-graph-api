import pandas as pd

def parse_adjacency_matrix_excel_to_sql(input_file, employees_sql, relations_sql, edges_sql):
    """
    Parse an Excel adjacency matrix of employees and their relations.
    Produces 3 SQL files with batch INSERT queries.

    Output: 3 SQL files with single batch INSERT for all records
    """

    df = pd.read_excel(input_file)
    # Get employee names from first row (starting from column index 1, skipping A1)
    employees = df.columns[1:].tolist()
    # Get employee names from first column (starting from row index 0)
    employee_names_from_col = df.iloc[:, 0].tolist()
    # Create employee ID mapping (starting from 1)
    employee_id_map = {emp: i + 1 for i, emp in enumerate(employees)}
    all_relations = set()
    edges = []  # List of (id_from, id_to, relation_string)

    for row_idx, row_emp in enumerate(employee_names_from_col):
        for col_idx, col_emp in enumerate(employees):
            if row_emp == col_emp:
                continue

            cell_value = df.iloc[row_idx, col_idx + 1]

            if cell_value is None or str(cell_value).strip() == '' or str(cell_value) == 'nan':
                continue

            relation_str = str(cell_value).strip()
            relations = [r.strip() for r in relation_str.split(',') if r.strip()]

            for relation in relations:
                all_relations.add(relation)
                edges.append((employee_id_map[row_emp], employee_id_map[col_emp], relation))

    # Create relation ID mapping (starting from 1), sorted alphabetically
    relation_id_map = {rel: i + 1 for i, rel in enumerate(sorted(all_relations))}

    with open(employees_sql, 'w', encoding="utf-8") as f:
        # f.write("CREATE TABLE IF NOT EXISTS employees (id INTEGER PRIMARY KEY, name VARCHAR(255));\n\n")
        f.write("INSERT INTO employees (id, name) VALUES\n")

        employee_values = []
        for emp in employees:
            emp_id = employee_id_map[emp]
            # Escape single quotes in employee names
            emp_name_escaped = emp.replace("'", "\\'")
            employee_values.append(f"    ({emp_id}, '{emp_name_escaped}')")

        f.write(",\n".join(employee_values))
        f.write("\n;\n")

    with open(relations_sql, 'w', encoding="utf-8") as f:
        # f.write("CREATE TABLE IF NOT EXISTS relations (id INTEGER PRIMARY KEY, name VARCHAR(255));\n\n")
        f.write("INSERT INTO relations (id, name) VALUES\n")

        relation_values = []
        for rel in sorted(all_relations):
            rel_id = relation_id_map[rel]
            # Escape single quotes in relation names
            rel_name_escaped = rel.replace("'", "\\'")
            relation_values.append(f"    ({rel_id}, '{rel_name_escaped}')")

        f.write(",\n".join(relation_values))
        f.write("\n;\n")

    with open(edges_sql, 'w', encoding="utf-8") as f:
        # f.write("CREATE TABLE IF NOT EXISTS edges (id_from INTEGER, id_to INTEGER, id_relation INTEGER);\n\n")
        f.write("INSERT INTO edges (id_from, id_to, id_relation) VALUES\n")

        edge_values = []
        for id_from, id_to, relation in edges:
            id_relation = relation_id_map[relation]
            edge_values.append(f"    ({id_from}, {id_to}, {id_relation})")

        f.write(",\n".join(edge_values))
        f.write("\n;\n")

    print(f"Generated {employees_sql}")
    print(f"Generated {relations_sql}")
    print(f"Generated {edges_sql}")
    print(f"Total employees: {len(employees)}")
    print(f"Total relations: {len(all_relations)}")
    print(f"Total edges: {len(edges)}")


if __name__ == "__main__":
    input_file = "adjacency_matrix.xlsx"

    employees_sql = "./sql/employees.sql"
    relations_sql = "./sql/relations.sql"
    edges_sql = "./sql/edges.sql"

    parse_adjacency_matrix_excel_to_sql(input_file, employees_sql, relations_sql, edges_sql)
