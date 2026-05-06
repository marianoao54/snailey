INSERT INTO admins (id, email, password_hash, name, role, is_active) 
VALUES (gen_random_uuid(), 'mariano3@mc4pc.com', '$2a$10$u1PU8NTNlPCrfnguyHRTJe87EQnxy0FTMs1N6BcPoNlwt59Phj5cq', 'Mariano', 'superadmin', true);
