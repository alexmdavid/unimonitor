-- Usuarios con roles
CREATE TABLE IF NOT EXISTS usuarios (
    id SERIAL PRIMARY KEY,
    nombre VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    rol VARCHAR(20) NOT NULL CHECK (rol IN ('estudiante','docente','monitor','admin')),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Plazas de monitoría
CREATE TABLE IF NOT EXISTS plazas (
    id SERIAL PRIMARY KEY,
    docente_id INT REFERENCES usuarios(id),
    asignatura VARCHAR(100) NOT NULL,
    codigo_asignatura VARCHAR(20),
    periodo_academico VARCHAR(20) NOT NULL,
    num_plazas INT NOT NULL DEFAULT 1,
    justificacion TEXT,
    requisitos TEXT,
    modalidad VARCHAR(20) CHECK (modalidad IN ('presencial','virtual','hibrido')),
    horario VARCHAR(100),
    fecha_cierre DATE,
    estado VARCHAR(20) DEFAULT 'pendiente' CHECK (estado IN ('pendiente','aprobada','rechazada','publicada','cerrada')),
    motivo_rechazo TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Postulaciones de estudiantes
CREATE TABLE IF NOT EXISTS postulaciones (
    id SERIAL PRIMARY KEY,
    plaza_id INT REFERENCES plazas(id),
    estudiante_id INT REFERENCES usuarios(id),
    estado VARCHAR(20) DEFAULT 'en_evaluacion' CHECK (estado IN ('en_evaluacion','aceptada','rechazada')),
    observaciones TEXT,
    documentos JSONB,
    progreso_evaluacion INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(plaza_id, estudiante_id)
);

-- Asignaciones monitor <-> plaza
CREATE TABLE IF NOT EXISTS asignaciones (
    id SERIAL PRIMARY KEY,
    plaza_id INT REFERENCES plazas(id),
    monitor_id INT REFERENCES usuarios(id),
    activo BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Sesiones de monitoría
CREATE TABLE IF NOT EXISTS sesiones (
    id SERIAL PRIMARY KEY,
    asignacion_id INT REFERENCES asignaciones(id),
    solicitante_id INT REFERENCES usuarios(id),
    tema VARCHAR(200) NOT NULL,
    descripcion TEXT,
    fecha_propuesta TIMESTAMP NOT NULL,
    modalidad VARCHAR(20) CHECK (modalidad IN ('presencial','virtual')),
    estado VARCHAR(20) DEFAULT 'pendiente' CHECK (estado IN ('pendiente','confirmada','rechazada','cancelada','realizada')),
    prioridad VARCHAR(20) DEFAULT 'normal' CHECK (prioridad IN ('normal','moderado','urgente')),
    created_at TIMESTAMP DEFAULT NOW()
);

-- Notificaciones
CREATE TABLE IF NOT EXISTS notificaciones (
    id SERIAL PRIMARY KEY,
    usuario_id INT REFERENCES usuarios(id),
    tipo VARCHAR(50),
    titulo VARCHAR(200),
    mensaje TEXT,
    leida BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW()
);
