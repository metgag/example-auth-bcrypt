import axios from "axios";

const api = axios.create({
  baseURL: "http://localhost:8030/api",
  headers: {
    "Content-Type": "application/json",
  },
});

export const register = (payload) => {
  return api.post("/auth/register", payload);
};

export const login = (payload) => {
  return api.post("/auth/login", payload);
};
