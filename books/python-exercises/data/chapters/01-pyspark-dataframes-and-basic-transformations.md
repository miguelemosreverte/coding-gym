---
title: PySpark DataFrames and Basic Transformations
slug: 01-pyspark-dataframes-and-basic-transformations
difficulty: intermediate
language: python
---

# PySpark DataFrames and Basic Transformations

## Theory

PySpark DataFrames are the primary abstraction for working with structured data in Apache Spark's Python API. Much like a table in a relational database or a pandas DataFrame, a PySpark DataFrame organizes data into named columns with defined types. However, unlike pandas, PySpark DataFrames are distributed across a cluster, enabling you to process massive datasets that would never fit into a single machine's memory. You create a SparkSession as the entry point to all Spark functionality, and from there you can build DataFrames from Python lists, CSV files, JSON, Parquet, databases, and more.

Transformations are operations you apply to a DataFrame to produce a new DataFrame. PySpark distinguishes between **narrow transformations** (like `select`, `filter`, `withColumn`) that operate on individual partitions without shuffling data, and **wide transformations** (like `groupBy`, `join`, `orderBy`) that require data movement across partitions. Transformations are **lazy** — Spark builds a logical execution plan but does not compute anything until an **action** (like `show()`, `collect()`, or `count()`) triggers execution. This lazy evaluation allows Spark's Catalyst optimizer to rewrite and optimize your query plan before any work is done.

Here is a minimal example that creates a DataFrame and applies basic transformations:

```python
from pyspark.sql import SparkSession
from pyspark.sql.functions import col, upper

spark = SparkSession.builder.appName("demo").getOrCreate()

data = [("Alice", 34, "Engineering"), ("Bob", 28, "Marketing")]
df = spark.createDataFrame(data, ["name", "age", "department"])

# Select and filter
result = df.select("name", "age").filter(col("age") > 30)
result.show()
```

You can also create computed columns with `withColumn` and perform aggregations with `groupBy`:

```python
from pyspark.sql.functions import avg

df_with_label = df.withColumn("name_upper", upper(col("name")))
avg_age = df.groupBy("department").agg(avg("age").alias("avg_age"))
avg_age.show()
```

Understanding these core operations — `select`, `filter`, `withColumn`, `groupBy`, `agg`, and `orderBy` — forms the foundation for all data engineering work in PySpark.

---

## Exercise 1: Building and Inspecting an Employee DataFrame

**Difficulty**: Easy

**Description**: Create a PySpark DataFrame from a list of employee records and perform basic inspection and selection. You will build the DataFrame, select specific columns, and filter rows based on a salary threshold.

```
+----------+------------+--------+
|   name   | department | salary |
+----------+------------+--------+
| Alice    | Engineering| 85000  |
| Bob      | Marketing  | 62000  |
| Charlie  | Engineering| 91000  |
| Diana    | HR         | 58000  |
| Eve      | Marketing  | 74000  |
| Frank    | HR         | 67000  |
+----------+------------+--------+
         |
         | SELECT name, salary
         | WHERE salary >= 70000
         | ORDER BY salary DESC
         v
+----------+--------+
|   name   | salary |
+----------+--------+
| Charlie  | 91000  |
| Alice    | 85000  |
| Eve      | 74000  |
+----------+--------+
```

**Expected Output**:
```
+-------+------+
|   name|salary|
+-------+------+
|Charlie| 91000|
|  Alice| 85000|
|    Eve| 74000|
+-------+------+
```

**Hints**:
- Use `spark.createDataFrame(data, schema)` where schema is a list of column name strings.
- Chain `.select()`, `.filter()`, and `.orderBy()` to build your query, and remember you can use `col("salary").desc()` for descending order.
- Call `.show()` at the end to trigger execution and display results.

**Starter Code**:
```python
from pyspark.sql import SparkSession
from pyspark.sql.functions import col

spark = SparkSession.builder.appName("exercise1").master("local[*]").getOrCreate()
spark.sparkContext.setLogLevel("ERROR")

employees = [
    ("Alice", "Engineering", 85000),
    ("Bob", "Marketing", 62000),
    ("Charlie", "Engineering", 91000),
    ("Diana", "HR", 58000),
    ("Eve", "Marketing", 74000),
    ("Frank", "HR", 67000),
]

# TODO: Create a DataFrame with columns: name, department, salary
# TODO: Select only name and salary where salary >= 70000
# TODO: Order by salary descending
# TODO: Show the result
```

## Exercise 2: Department-Level Aggregations with Computed Columns

**Difficulty**: Medium

**Description**: Starting from a product sales DataFrame, add a computed column for total revenue (quantity * price), then group by category to compute aggregated statistics. Finally, filter to show only categories with more than one product and order by total revenue descending.

```
+--------+----------+--------+-------+
|product | category |quantity| price |
+--------+----------+--------+-------+
| Laptop |Electronics|   30  | 999.99|
| Phone  |Electronics|   80  | 499.99|
| Desk   | Furniture |   50  | 249.99|
| Chair  | Furniture |   70  | 179.99|
| Tablet |Electronics|   45  | 329.99|
| Lamp   |  Lighting |   20  | 59.99 |
+--------+----------+--------+-------+
         |
         | withColumn("revenue", quantity * price)
         | groupBy("category")
         | agg(count, sum(revenue), avg(price))
         | filter(product_count > 1)
         | orderBy(total_revenue DESC)
         v
+----------+-------------+-------------+---------+
| category |product_count|total_revenue|avg_price|
+----------+-------------+-------------+---------+
|Electronics|     3       |  59849.25   | 609.99  |
| Furniture |     2       |  25099.80   | 214.99  |
+----------+-------------+-------------+---------+
```

**Expected Output**:
```
+-----------+-------------+-------------+---------+
|   category|product_count|total_revenue|avg_price|
+-----------+-------------+-------------+---------+
|Electronics|            3|     59849.25|   609.99|
|  Furniture|            2|      25099.8|   214.99|
+-----------+-------------+-------------+---------+
```

**Hints**:
- Use `withColumn("revenue", col("quantity") * col("price"))` to create the computed column before grouping.
- Inside `.agg()`, you can pass multiple aggregate expressions: `count("product").alias("product_count")`, `sum("revenue").alias("total_revenue")`, `round(avg("price"), 2).alias("avg_price")`.
- After aggregation, use `.filter(col("product_count") > 1)` and then `.orderBy(col("total_revenue").desc())`.

**Starter Code**:
```python
from pyspark.sql import SparkSession
from pyspark.sql.functions import col, count, sum, avg, round

spark = SparkSession.builder.appName("exercise2").master("local[*]").getOrCreate()
spark.sparkContext.setLogLevel("ERROR")

sales = [
    ("Laptop", "Electronics", 30, 999.99),
    ("Phone", "Electronics", 80, 499.99),
    ("Desk", "Furniture", 50, 249.99),
    ("Chair", "Furniture", 70, 179.99),
    ("Tablet", "Electronics", 45, 329.99),
    ("Lamp", "Lighting", 20, 59.99),
]

# TODO: Create DataFrame with columns: product, category, quantity, price
# TODO: Add a "revenue" column (quantity * price)
# TODO: Group by category and compute:
#       - product_count (count of products)
#       - total_revenue (sum of revenue)
#       - avg_price (average price, rounded to 2 decimals)
# TODO: Filter categories with more than 1 product
# TODO: Order by total_revenue descending
# TODO: Show the result
```

## Exercise 3: Multi-Step Pipeline with Joins, Window Functions, and Ranking

**Difficulty**: Hard

**Description**: Build a complete data pipeline that joins two DataFrames (employees and departments), applies a window function to rank employees by salary within each department, and then selects the top earner from each department. This exercise combines joins, window functions, filtering, and column formatting into a single pipeline.

```
EMPLOYEES                         DEPARTMENTS
+----+-------+--------+------+   +--------+-----------+
| id | name  | dept_id|salary|   | dept_id| dept_name |
+----+-------+--------+------+   +--------+-----------+
|  1 | Alice |   10   | 95000|   |   10   |Engineering|
|  2 | Bob   |   20   | 72000|   |   20   | Marketing |
|  3 |Charlie|   10   | 88000|   |   30   |   Finance |
|  4 | Diana |   30   | 91000|   +--------+-----------+
|  5 | Eve   |   20   | 78000|
|  6 | Frank |   30   | 85000|
|  7 | Grace |   10   | 92000|
+----+-------+--------+------+
         |
         | JOIN on dept_id
         | WINDOW: rank() over (partition by dept_name, order by salary DESC)
         | FILTER: rank == 1
         | SELECT & ORDER BY dept_name
         v
+-----------+-------+------+
| dept_name | name  |salary|
+-----------+-------+------+
|Engineering| Alice | 95000|
|   Finance | Diana | 91000|
| Marketing | Eve   | 78000|
+-----------+-------+------+
```

**Expected Output**:
```
+-----------+-----+------+
|  dept_name| name|salary|
+-----------+-----+------+
|Engineering|Alice| 95000|
|    Finance|Diana| 91000|
|  Marketing|  Eve| 78000|
+-----------+-----+------+
```

**Hints**:
- Join the two DataFrames with `employees.join(departments, "dept_id")` — using a string for the join key avoids duplicate columns.
- Import `Window` from `pyspark.sql.window` and `rank` from `pyspark.sql.functions`. Define a window spec with `Window.partitionBy("dept_name").orderBy(col("salary").desc())`.
- Apply the rank with `.withColumn("rank", rank().over(window_spec))`, then filter where rank equals 1, select the final columns, and order by `dept_name`.

**Starter Code**:
```python
from pyspark.sql import SparkSession
from pyspark.sql.functions import col, rank
from pyspark.sql.window import Window

spark = SparkSession.builder.appName("exercise3").master("local[*]").getOrCreate()
spark.sparkContext.setLogLevel("ERROR")

emp_data = [
    (1, "Alice", 10, 95000),
    (2, "Bob", 20, 72000),
    (3, "Charlie", 10, 88000),
    (4, "Diana", 30, 91000),
    (5, "Eve", 20, 78000),
    (6, "Frank", 30, 85000),
    (7, "Grace", 10, 92000),
]

dept_data = [
    (10, "Engineering"),
    (20, "Marketing"),
    (30, "Finance"),
]

# TODO: Create employees DataFrame with columns: id, name, dept_id, salary
# TODO: Create departments DataFrame with columns: dept_id, dept_name
# TODO: Join employees with departments on dept_id
# TODO: Define a window spec partitioned by dept_name, ordered by salary descending
# TODO: Add a "rank" column using rank() over the window spec
# TODO: Filter to keep only rank 1 (top earner per department)
# TODO: Select dept_name, name, salary and order by dept_name
# TODO: Show the result
```