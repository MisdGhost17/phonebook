CREATE TABLE fam (
    f_id SERIAL PRIMARY KEY,
    f_value VARCHAR(25)
);

CREATE TABLE name_ (
    n_id SERIAL PRIMARY KEY,
    n_value VARCHAR(25)
);

CREATE TABLE otc (
    o_id SERIAL PRIMARY KEY,
    o_value VARCHAR(25)
);

CREATE TABLE street (
    s_id SERIAL PRIMARY KEY,
    s_value VARCHAR(25)
);

CREATE TABLE main (
    uid SERIAL PRIMARY KEY,
    fam INTEGER,
    name_ INTEGER,
    otc INTEGER,
    street INTEGER,
    bldn VARCHAR(10),
    bldn_k VARCHAR(10),
    appr INTEGER,
    telephone VARCHAR(20) UNIQUE,

    CONSTRAINT fk_main_fam
        FOREIGN KEY (fam) REFERENCES fam(f_id)
        ON DELETE RESTRICT ON UPDATE CASCADE,

    CONSTRAINT fk_main_name
        FOREIGN KEY (name_) REFERENCES name_(n_id)
        ON DELETE RESTRICT ON UPDATE CASCADE,

    CONSTRAINT fk_main_otc
        FOREIGN KEY (otc) REFERENCES otc(o_id)
        ON DELETE RESTRICT ON UPDATE CASCADE,

    CONSTRAINT fk_main_street
        FOREIGN KEY (street) REFERENCES street(s_id)
        ON DELETE RESTRICT ON UPDATE CASCADE
);
