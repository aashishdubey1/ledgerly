CREATE TABLE wallets (
    id UUID PRIMARY KEY ,
    balance NUMERIC(15,2) DEFAULT 0,
    user_id UUID NOT NULL ,

    FOREIGN KEY(user_id)
    REFERENCES users(id) 
)