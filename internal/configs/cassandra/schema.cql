CREATE KEYSPACE IF NOT EXISTS vortex WITH replication = 
{'class': 'SimpleStrategy', 'replication_factor': 3};

CREATE TABLE IF NOT EXISTS vortex.tasks (
    task_id uuid, 
    job_name text,
    priority int,
    status text,
    retry_count int,
    execution_time duration,

    PRIMARY KEY (task_id)

) WITH comment='vortex tasks';

INSERT INTO vortex.tasks (task_id, job_name, priority, status, retry_count, execution_time) VALUES (6e1fc47d-48e8-4b50-adbc-b825856768a5, 'job_1', 1, 'PENDING', 3, 0m0s);
INSERT INTO vortex.tasks (task_id, job_name, priority, status, retry_count, execution_time) VALUES (7a20314f-c2f1-413d-94da-b5ad28ce849a, 'job_2', 2, 'PENDING', 2, 0m0s);
INSERT INTO vortex.tasks (task_id, job_name, priority, status, retry_count, execution_time) VALUES (4a9adf9f-c2a6-4e97-b3fd-278f633d2c74, 'job_3', 7, 'PENDING', 6, 0m0s);

SELECT * FROM vortex.tasks;
