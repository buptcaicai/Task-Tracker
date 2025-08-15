interface User {
    id: number;
    username: string;
    roles: string[];
}

let _token: string | null = localStorage.getItem("token");
let _refreshToken: string | null = localStorage.getItem("refreshToken");
let _storagedUser = localStorage.getItem("user");
let _user: User | null = null;
if (_storagedUser) {
    _user = JSON.parse(_storagedUser);
}

export const authService = {
    isLoggedIn: false,
    login(user: User, token: string, refreshToken: string) {
        this.isLoggedIn = true;
        _user = user;
        _token = token;
        _refreshToken = refreshToken;
        localStorage.setItem("user", JSON.stringify(user));
        localStorage.setItem("token", token);
        localStorage.setItem("refreshToken", refreshToken);
    },
    logout() {
        this.isLoggedIn = false;
        _user = null;
        _token = null;
        _refreshToken = null;
        localStorage.removeItem("user");
        localStorage.removeItem("token");
        localStorage.removeItem("refreshToken");
    },
    getUsername() {
        return _user?.username;
    },
    getRoles() {
        return _user?.roles;
    },
    getToken() {
        return _token;
    },
    getRefreshToken() {
        return _refreshToken;
    }
};
