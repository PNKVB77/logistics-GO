from flask import Flask, render_template, request, redirect, url_for, session, jsonify
from db import get_connection
import hashlib
import re
from functools import wraps
from datetime import datetime

app = Flask(__name__)
app.secret_key = 'kultura_logistics_2025'


# Добавляем колонку must_change_password если её нет (миграция)
def _migrate_db():
    try:
        conn = get_connection()
        conn.execute("ALTER TABLE Users ADD COLUMN must_change_password INTEGER DEFAULT 0")
        conn.commit()
        conn.close()
    except Exception:
        pass  # Колонка уже существует

_migrate_db()

def q(conn, sql, *args):
    """Helper: execute query with proper SQLite parameter handling"""
    cursor = conn.cursor()
    if args:
        # Flatten single-item args and ensure proper types
        params = tuple(
            int(a) if isinstance(a, str) and a.isdigit() else a
            for a in args
        )
        cursor.execute(sql, params)
    else:
        cursor.execute(sql)
    return cursor

@app.after_request
def no_cache(response):
    """Запрещаем браузеру кэшировать ВСЕ страницы"""
    response.headers['Cache-Control'] = 'no-store, no-cache, must-revalidate, max-age=0'
    response.headers['Pragma'] = 'no-cache'
    response.headers['Expires'] = '0'
    return response

@app.before_request
def check_role_access():
    """Проверяем что роль пользователя соответствует запрашиваемой странице"""
    # Публичные маршруты — пропускаем
    if request.endpoint in ('login', 'logout', 'static', 'forgot_password', 'change_password', None):
        return
    if 'user_id' not in session:
        return redirect(url_for('login'))
    role = session.get('role')
    path = request.path

    # Водитель — только /driver/* и разрешённые маршруты для рейсов
    driver_allowed = ['/driver', '/trips/start/', '/trips/finish/', '/logout']
    if role == 'driver':
        allowed = any(path.startswith(p) for p in driver_allowed)
        if not allowed:
            return redirect(url_for('driver_dashboard'))

    # Логист — не может в /users/* и /admin/*
    if role == 'logist' and path.startswith('/users'):
        session['flash_message'] = 'Недостаточно прав.'
        session['flash_type'] = 'error'
        return redirect(url_for('dashboard'))

def hash_password(password):
    return hashlib.sha256(password.encode()).hexdigest()

def calc_progress(started_at, estimated_hours):
    """Вычислить % прогресса рейса по реальному времени"""
    if not started_at:
        return 0
    # Если пришла строка — конвертируем в datetime
    if isinstance(started_at, str):
        try:
            started_at = datetime.strptime(started_at[:19], '%Y-%m-%d %H:%M:%S')
        except (ValueError, TypeError):
            return 0
    elapsed = (datetime.now() - started_at).total_seconds()
    total = (estimated_hours or 8) * 3600
    if total <= 0:
        return 0
    pct = int(min((elapsed / total) * 100, 99))
    return max(pct, 1)

def login_required(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        if 'user_id' not in session:
            return redirect(url_for('login'))
        return f(*args, **kwargs)
    return decorated

def admin_required(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        if 'user_id' not in session:
            return redirect(url_for('login'))
        if session.get('role') != 'admin':
            session['flash_message'] = 'Недостаточно прав.'
            session['flash_type'] = 'error'
            return redirect(url_for('dashboard'))
        return f(*args, **kwargs)
    return decorated

# ===== АВТОРИЗАЦИЯ =====

@app.route('/')
def index():
    if 'user_id' not in session:
        return redirect(url_for('login'))
    if session.get('role') == 'driver':
        return redirect(url_for('driver_dashboard'))
    return redirect(url_for('dashboard'))

@app.route('/login', methods=['GET', 'POST'])
def login():
    error = None
    if request.method == 'POST':
        login_input = request.form['login'].strip()
        password = request.form['password']
        if not login_input or not password:
            error = 'Введите логин и пароль'
        else:
            hashed = hash_password(password)
            conn = get_connection()
            cursor = conn.cursor()
            cursor.execute(
                "SELECT id, full_name, role FROM Users WHERE login=? AND password_hash=?",
                (login_input, hashed)
            )
            user = cursor.fetchone()
            conn.close()
            if user:
                session['user_id'] = user[0]
                session['full_name'] = user[1]
                session['role'] = user[2]
                # Проверяем флаг принудительной смены пароля
                conn2 = get_connection()
                cur2 = conn2.cursor()
                cur2.execute("SELECT must_change_password FROM Users WHERE id=?", (user[0],))
                row = cur2.fetchone()
                conn2.close()
                if row and row[0] == 1:
                    return redirect(url_for('change_password'))
                if user[2] == 'driver':
                    return redirect(url_for('driver_dashboard'))
                return redirect(url_for('dashboard'))
            else:
                error = 'Неверный логин или пароль'
    return render_template('login.html', error=error)

@app.route('/logout')
def logout():
    session.clear()
    return redirect(url_for('login'))

# ===== ПРОФИЛЬ =====

@app.route('/profile', methods=['GET', 'POST'])
@login_required
def profile():
    error = None
    if request.method == 'POST':
        old_password = request.form['old_password']
        new_password = request.form['new_password']
        confirm = request.form['confirm_password']
        if not old_password or not new_password or not confirm:
            error = 'Заполните все поля'
        elif new_password != confirm:
            error = 'Новые пароли не совпадают'
        elif len(new_password) < 8 or not re.search(r'\d', new_password):
            error = 'Пароль должен быть не менее 8 символов и содержать хотя бы одну цифру'
        else:
            conn = get_connection()
            cursor = conn.cursor()
            cursor.execute(
                "SELECT id FROM Users WHERE id=? AND password_hash=?",
                (session['user_id'], hash_password(old_password))
            )
            user = cursor.fetchone()
            if not user:
                conn.close()
                error = 'Текущий пароль неверный'
            else:
                cursor.execute(
                    "UPDATE Users SET password_hash=? WHERE id=?",
                    (hash_password(new_password), session['user_id'])
                )
                conn.commit()
                conn.close()
                session['flash_message'] = 'Пароль успешно изменён!'
                return redirect(url_for('profile'))
    return render_template('profile.html', active_page='profile', error=error)

# ===== ПОЛЬЗОВАТЕЛИ =====

@app.route('/users')
@admin_required
def users():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT id, login, full_name, role FROM Users ORDER BY full_name")
    users_list = cursor.fetchall()
    conn.close()
    return render_template('users.html', users=users_list, active_page='users')

@app.route('/users/add', methods=['GET', 'POST'])
@admin_required
def add_user():
    error = None
    if request.method == 'POST':
        login_val = request.form['login'].strip()
        full_name = request.form['full_name'].strip()
        password = request.form['password']
        role = request.form['role']
        if not login_val or not full_name or not password:
            error = 'Заполните все поля'
        elif len(password) < 8 or not re.search(r'\d', password):
            error = 'Пароль должен быть не менее 8 символов и содержать хотя бы одну цифру'
        else:
            try:
                conn = get_connection()
                cursor = conn.cursor()
                cursor.execute(
                    "INSERT INTO Users (login, password_hash, role, full_name) VALUES (?, ?, ?, ?)",
                    (login_val, hash_password(password), role, full_name)
                )
                conn.commit()
                conn.close()
                session['flash_message'] = f'Пользователь {full_name} добавлен!'
                return redirect(url_for('users'))
            except Exception:
                error = 'Такой логин уже существует'
    return render_template('user_form.html', active_page='users', error=error)

@app.route('/users/delete/<int:id>')
@admin_required
def delete_user(id):
    if id == session['user_id']:
        session['flash_message'] = 'Нельзя удалить самого себя!'
        session['flash_type'] = 'error'
        return redirect(url_for('users'))
    conn = get_connection()
    cursor = conn.cursor()
    try:
        # Обнуляем ссылки на пользователя в заказах перед удалением
        cursor.execute("UPDATE Orders SET created_by = NULL WHERE created_by = ?", (int(id),))
        cursor.execute("DELETE FROM Users WHERE id = ?", (int(id),))
        conn.commit()
        session['flash_message'] = 'Пользователь удалён.'
    except Exception as e:
        conn.rollback()
        session['flash_message'] = f'Ошибка удаления: {e}'
        session['flash_type'] = 'error'
    finally:
        conn.close()
    return redirect(url_for('users'))


@app.route('/users/edit/<int:id>', methods=['GET', 'POST'])
@admin_required
def edit_user(id):
    conn = get_connection()
    cursor = conn.cursor()
    error = None
    cursor.execute("SELECT id, login, full_name, role FROM Users WHERE id=?", (int(id),))
    user = cursor.fetchone()
    if not user:
        conn.close()
        return redirect(url_for('users'))

    if request.method == 'POST':
        login_val = request.form['login'].strip()
        full_name = request.form['full_name'].strip()
        new_password = request.form.get('password', '').strip()
        role = request.form['role']

        if not login_val or not full_name:
            error = 'Заполните все обязательные поля'
        else:
            try:
                if new_password:
                    if len(new_password) < 8 or not re.search(r'\d', new_password):
                        error = 'Пароль: минимум 8 символов и одна цифра'
                    else:
                        cursor.execute(
                            "UPDATE Users SET login=?, full_name=?, role=?, password_hash=? WHERE id=?",
                            (login_val, full_name, role, hash_password(new_password), int(id))
                        )
                else:
                    cursor.execute(
                        "UPDATE Users SET login=?, full_name=?, role=? WHERE id=?",
                        (login_val, full_name, role, int(id))
                    )
                if not error:
                    conn.commit()
                    conn.close()
                    session['flash_message'] = f'Пользователь {full_name} обновлён.'
                    return redirect(url_for('users'))
            except Exception:
                error = 'Такой логин уже существует'

    conn.close()
    return render_template('user_edit_form.html',
                           user=user, error=error, active_page='users')


@app.route('/forgot_password', methods=['GET', 'POST'])
def forgot_password():
    import random, string
    result = None
    error = None
    if request.method == 'POST':
        login_input = request.form.get('login', '').strip()
        if not login_input:
            error = 'Введите логин'
        else:
            conn = get_connection()
            cursor = conn.cursor()
            cursor.execute("SELECT id, full_name FROM Users WHERE login=?", (login_input,))
            user = cursor.fetchone()
            if not user:
                error = 'Пользователь с таким логином не найден'
                conn.close()
            else:
                # Генерируем временный пароль Temp_XXXX
                digits = ''.join(random.choices(string.digits, k=4))
                temp_password = f'Temp_{digits}'
                cursor.execute(
                    "UPDATE Users SET password_hash=?, must_change_password=1 WHERE id=?",
                    (hash_password(temp_password), user[0])
                )
                conn.commit()
                conn.close()
                result = {
                    'full_name': user[1],
                    'temp_password': temp_password
                }
    return render_template('forgot_password.html', result=result, error=error)


@app.route('/change_password', methods=['GET', 'POST'])
@login_required
def change_password():
    error = None
    if request.method == 'POST':
        new_password = request.form.get('password', '').strip()
        confirm = request.form.get('confirm', '').strip()
        if not new_password or not confirm:
            error = 'Заполните оба поля'
        elif new_password != confirm:
            error = 'Пароли не совпадают'
        elif len(new_password) < 8 or not re.search(r'\d', new_password):
            error = 'Пароль: минимум 8 символов и одна цифра'
        else:
            conn = get_connection()
            cursor = conn.cursor()
            cursor.execute(
                "UPDATE Users SET password_hash=?, must_change_password=0 WHERE id=?",
                (hash_password(new_password), int(session['user_id']))
            )
            conn.commit()
            conn.close()
            session['flash_message'] = 'Пароль успешно изменён!'
            if session.get('role') == 'driver':
                return redirect(url_for('driver_dashboard'))
            return redirect(url_for('dashboard'))
    return render_template('change_password.html', error=error)

# ===== DASHBOARD =====

@app.route('/dashboard')
@login_required
def dashboard():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT COUNT(*) FROM Orders")
    orders_count = cursor.fetchone()[0]
    cursor.execute("SELECT COUNT(*) FROM Drivers WHERE status='available'")
    drivers_available = cursor.fetchone()[0]
    cursor.execute("SELECT COUNT(*) FROM Vehicles WHERE status='available'")
    vehicles_available = cursor.fetchone()[0]
    cursor.execute("SELECT COUNT(*) FROM Trips WHERE status='in_progress'")
    trips_active = cursor.fetchone()[0]

    # Активные рейсы с реальным прогрессом
    cursor.execute("""
        SELECT t.id, o.cargo_name, d.full_name, v.brand, v.model,
               v.plate_number, t.trip_date, r.distance_km, t.notes,
               t.started_at, t.estimated_hours
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Drivers d ON t.driver_id = d.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        JOIN Routes r ON o.route_id = r.id
        WHERE t.status = 'in_progress'
    """)
    raw_trips = cursor.fetchall()
    active_trips = []
    for t in raw_trips:
        pct = calc_progress(t[9], t[10] or 8)
        active_trips.append(list(t) + [pct])

    cursor.execute("""
        SELECT o.id, o.cargo_name, o.weight_tons, o.order_date, o.status,
               r.origin, r.destination
        FROM Orders o
        LEFT JOIN Routes r ON o.route_id = r.id
        ORDER BY o.order_date DESC
    """)
    recent_orders = cursor.fetchall()
    conn.close()
    return render_template('dashboard.html',
                           active_page='dashboard',
                           orders_count=orders_count,
                           drivers_available=drivers_available,
                           vehicles_available=vehicles_available,
                           trips_active=trips_active,
                           active_trips=active_trips,
                           recent_orders=recent_orders)

# ===== ВОДИТЕЛИ =====

@app.route('/drivers')
@login_required
def drivers():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT id, full_name, phone, license_category, status FROM Drivers ORDER BY full_name")
    drivers_list = cursor.fetchall()
    conn.close()
    return render_template('drivers.html', drivers=drivers_list, active_page='drivers')

@app.route('/drivers/add', methods=['GET', 'POST'])
@login_required
def add_driver():
    if request.method == 'POST':
        full_name = request.form['full_name'].strip()
        phone = request.form['phone'].strip()
        license_category = request.form['license_category']
        if not full_name:
            return render_template('driver_form.html', driver=None, active_page='drivers',
                                   error='Введите ФИО водителя')
        conn = get_connection()
        cursor = conn.cursor()
        cursor.execute(
            "INSERT INTO Drivers (full_name, phone, license_category, status) VALUES (?, ?, ?, 'available')",
            (full_name, phone, license_category)
        )
        conn.commit()
        conn.close()
        session['flash_message'] = 'Водитель успешно добавлен!'
        return redirect(url_for('drivers'))
    return render_template('driver_form.html', driver=None, active_page='drivers', error=None)

@app.route('/drivers/edit/<int:id>', methods=['GET', 'POST'])
@login_required
def edit_driver(id):
    conn = get_connection()
    cursor = conn.cursor()
    if request.method == 'POST':
        full_name = request.form['full_name'].strip()
        phone = request.form['phone'].strip()
        license_category = request.form['license_category']
        status = request.form['status']
        if not full_name:
            cursor.execute("SELECT id, full_name, phone, license_category, status FROM Drivers WHERE id=?", (id,))
            driver = cursor.fetchone()
            conn.close()
            return render_template('driver_form.html', driver=driver, active_page='drivers',
                                   error='Введите ФИО водителя')
        cursor.execute(
            "UPDATE Drivers SET full_name=?, phone=?, license_category=?, status=? WHERE id=?",
            (full_name, phone, license_category, status, id)
        )
        conn.commit()
        conn.close()
        session['flash_message'] = 'Данные водителя обновлены!'
        return redirect(url_for('drivers'))
    cursor.execute("SELECT id, full_name, phone, license_category, status FROM Drivers WHERE id=?", (id,))
    driver = cursor.fetchone()
    conn.close()
    return render_template('driver_form.html', driver=driver, active_page='drivers', error=None)

@app.route('/drivers/delete/<int:id>')
@admin_required
def delete_driver(id):
    conn = get_connection()
    cursor = conn.cursor()
    # Проверяем нет ли активных рейсов
    cursor.execute("SELECT COUNT(*) FROM Trips WHERE driver_id=? AND status IN ('assigned','in_progress')", (id,))
    active = cursor.fetchone()[0]
    if active > 0:
        conn.close()
        session['flash_message'] = 'Нельзя удалить водителя — есть активные рейсы!'
        session['flash_type'] = 'error'
        return redirect(url_for('drivers'))
    # Обнуляем связи в завершённых рейсах
    cursor.execute("UPDATE Trips SET driver_id=NULL WHERE driver_id=?", (id,))
    cursor.execute("DELETE FROM Drivers WHERE id=?", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Водитель удалён.'
    return redirect(url_for('drivers'))

# ===== ТРАНСПОРТ =====

@app.route('/vehicles')
@login_required
def vehicles():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT id, brand, model, plate_number, capacity_tons, status FROM Vehicles ORDER BY brand")
    vehicles_list = cursor.fetchall()
    conn.close()
    return render_template('vehicles.html', vehicles=vehicles_list, active_page='vehicles')

@app.route('/vehicles/add', methods=['GET', 'POST'])
@login_required
def add_vehicle():
    if request.method == 'POST':
        brand = request.form['brand'].strip()
        model = request.form['model'].strip()
        plate = request.form['plate_number'].strip()
        capacity = request.form['capacity_tons']
        if not brand or not model or not plate:
            return render_template('vehicle_form.html', vehicle=None, active_page='vehicles',
                                   error='Заполните все обязательные поля')
        conn = get_connection()
        cursor = conn.cursor()
        cursor.execute(
            "INSERT INTO Vehicles (brand, model, plate_number, capacity_tons, status, min_license) VALUES (?, ?, ?, ?, 'available', 'B')",
            (brand, model, plate, float(capacity))
        )
        conn.commit()
        conn.close()
        session['flash_message'] = 'Транспортное средство добавлено!'
        return redirect(url_for('vehicles'))
    return render_template('vehicle_form.html', vehicle=None, active_page='vehicles', error=None)

@app.route('/vehicles/edit/<int:id>', methods=['GET', 'POST'])
@login_required
def edit_vehicle(id):
    conn = get_connection()
    cursor = conn.cursor()
    if request.method == 'POST':
        cursor.execute(
            "UPDATE Vehicles SET brand=?, model=?, plate_number=?, capacity_tons=?, status=? WHERE id=?",
            (request.form['brand'], request.form['model'], request.form['plate_number'],
            request.form['capacity_tons'], request.form['status'], id)
        )
        conn.commit()
        conn.close()
        session['flash_message'] = 'Данные транспорта обновлены!'
        return redirect(url_for('vehicles'))
    cursor.execute("SELECT id, brand, model, plate_number, capacity_tons, status FROM Vehicles WHERE id=?", (id,))
    vehicle = cursor.fetchone()
    conn.close()
    return render_template('vehicle_form.html', vehicle=vehicle, active_page='vehicles', error=None)

@app.route('/vehicles/delete/<int:id>')
@admin_required
def delete_vehicle(id):
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT COUNT(*) FROM Trips WHERE vehicle_id=? AND status IN ('assigned','in_progress')", (id,))
    active = cursor.fetchone()[0]
    if active > 0:
        conn.close()
        session['flash_message'] = 'Нельзя удалить машину — есть активные рейсы!'
        session['flash_type'] = 'error'
        return redirect(url_for('vehicles'))
    cursor.execute("UPDATE Trips SET vehicle_id=NULL WHERE vehicle_id=?", (id,))
    cursor.execute("DELETE FROM Vehicles WHERE id=?", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Транспортное средство удалено.'
    return redirect(url_for('vehicles'))

# ===== МАРШРУТЫ =====

@app.route('/routes')
@login_required
def routes():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT id, origin, destination, distance_km FROM Routes ORDER BY destination")
    routes_list = cursor.fetchall()
    conn.close()
    return render_template('routes.html', routes=routes_list, active_page='routes')

@app.route('/routes/add', methods=['GET', 'POST'])
@login_required
def add_route():
    if request.method == 'POST':
        origin = request.form['origin'].strip()
        destination = request.form['destination'].strip()
        distance = request.form['distance_km']
        if not origin or not destination:
            return render_template('route_form.html', route=None, active_page='routes',
                                   error='Заполните откуда и куда')
        conn = get_connection()
        cursor = conn.cursor()
        cursor.execute("INSERT INTO Routes (origin, destination, distance_km) VALUES (?, ?, ?)", (origin, destination, distance))
        conn.commit()
        conn.close()
        session['flash_message'] = 'Маршрут добавлен!'
        return redirect(url_for('routes'))
    return render_template('route_form.html', route=None, active_page='routes', error=None)

@app.route('/routes/edit/<int:id>', methods=['GET', 'POST'])
@login_required
def edit_route(id):
    conn = get_connection()
    cursor = conn.cursor()
    if request.method == 'POST':
        cursor.execute(
            "UPDATE Routes SET origin=?, destination=?, distance_km=? WHERE id=?",
            (request.form['origin'], request.form['destination'], request.form['distance_km'], id)
        )
        conn.commit()
        conn.close()
        session['flash_message'] = 'Маршрут обновлён!'
        return redirect(url_for('routes'))
    cursor.execute("SELECT id, origin, destination, distance_km FROM Routes WHERE id=?", (id,))
    route = cursor.fetchone()
    conn.close()
    return render_template('route_form.html', route=route, active_page='routes', error=None)

@app.route('/routes/delete/<int:id>')
@admin_required
def delete_route(id):
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT COUNT(*) FROM Orders WHERE route_id=?", (id,))
    used = cursor.fetchone()[0]
    if used > 0:
        conn.close()
        session['flash_message'] = 'Нельзя удалить маршрут — он используется в заказах!'
        session['flash_type'] = 'error'
        return redirect(url_for('routes'))
    cursor.execute("DELETE FROM Routes WHERE id=?", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Маршрут удалён.'
    return redirect(url_for('routes'))

# ===== ЗАКАЗЫ =====

@app.route('/orders')
@login_required
def orders():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("""
        SELECT o.id, o.cargo_name, o.weight_tons, o.order_date, o.status,
               r.origin, r.destination
        FROM Orders o
        LEFT JOIN Routes r ON o.route_id = r.id
        ORDER BY o.order_date DESC
    """)
    orders_list = cursor.fetchall()
    conn.close()
    return render_template('orders.html', orders=orders_list, active_page='orders')

@app.route('/orders/add', methods=['GET', 'POST'])
@login_required
def add_order():
    conn = get_connection()
    cursor = conn.cursor()
    if request.method == 'POST':
        cargo = request.form['cargo_name'].strip()
        if not cargo:
            cursor.execute("SELECT id, origin, destination FROM Routes ORDER BY destination")
            routes_list = cursor.fetchall()
            conn.close()
            return render_template('order_form.html', order=None, routes=routes_list,
                                   active_page='orders', error='Введите наименование груза')
        cursor.execute(
            "INSERT INTO Orders (cargo_name, weight_tons, order_date, status, route_id, created_by) VALUES (?, ?, ?, 'new', ?, ?)",
            (cargo, request.form['weight_tons'],
            request.form['order_date'], request.form['route_id'], session['user_id'])
        )
        conn.commit()
        conn.close()
        session['flash_message'] = 'Заказ создан!'
        return redirect(url_for('orders'))
    cursor.execute("SELECT id, origin, destination FROM Routes ORDER BY destination")
    routes_list = cursor.fetchall()
    conn.close()
    return render_template('order_form.html', order=None, routes=routes_list, active_page='orders', error=None)

@app.route('/orders/delete/<int:id>')
@admin_required
def delete_order(id):
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT COUNT(*) FROM Trips WHERE order_id=?", (id,))
    used = cursor.fetchone()[0]
    if used > 0:
        conn.close()
        session['flash_message'] = 'Нельзя удалить заказ — для него создан рейс!'
        session['flash_type'] = 'error'
        return redirect(url_for('orders'))
    cursor.execute("DELETE FROM Orders WHERE id=?", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Заказ удалён.'
    return redirect(url_for('orders'))

# ===== РЕЙСЫ =====

@app.route('/trips')
@login_required
def trips():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("""
        SELECT t.id, o.cargo_name, d.full_name, v.brand || ' ' || v.model,
               v.plate_number, t.trip_date, t.status, t.notes,
               t.scheduled_start
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Drivers d ON t.driver_id = d.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        ORDER BY t.trip_date DESC
    """)
    trips_list = cursor.fetchall()
    conn.close()
    # Автозапуск рейсов у которых scheduled_start <= now
    _auto_start_trips()
    _release_rested_drivers()
    return render_template('trips.html', trips=trips_list, active_page='trips')

def _release_rested_drivers():
    """Освобождаем водителей у которых закончился отдых"""
    try:
        conn = get_connection()
        cursor = conn.cursor()
        cursor.execute("""
            UPDATE Drivers SET status='available', rest_until=NULL
            WHERE status='resting' AND rest_until IS NOT NULL AND rest_until <= datetime('now','localtime')
        """)
        conn.commit()
        conn.close()
    except Exception:
        pass

def _auto_start_trips():
    """Автоматически запускает рейсы у которых пришло время старта"""
    try:
        conn = get_connection()
        cursor = conn.cursor()
        cursor.execute("""
            SELECT id FROM Trips
            WHERE status='assigned'
            AND scheduled_start IS NOT NULL
            AND scheduled_start <= datetime('now','localtime')
        """)
        to_start = cursor.fetchall()
        for row in to_start:
            tid = row[0]
            cursor.execute("""
                SELECT r.distance_km FROM Trips t
                JOIN Orders o ON t.order_id = o.id
                JOIN Routes r ON o.route_id = r.id
                WHERE t.id = ?
            """, (tid,))
            route = cursor.fetchone()
            estimated_hours = round(route[0] / 60, 2) if route and route[0] else 8.0
            cursor.execute(
                "UPDATE Trips SET status='in_progress', started_at=datetime('now','localtime'), estimated_hours=? WHERE id=?",
                estimated_hours, tid
            )
            cursor.execute("UPDATE Orders SET status='in_progress' WHERE id=(SELECT order_id FROM Trips WHERE id=?)", (tid,))
            cursor.execute("UPDATE Drivers SET status='on_trip' WHERE id=(SELECT driver_id FROM Trips WHERE id=?)", (tid,))
            cursor.execute("UPDATE Vehicles SET status='on_trip' WHERE id=(SELECT vehicle_id FROM Trips WHERE id=?)", (tid,))
        conn.commit()
        conn.close()
    except Exception:
        pass

@app.route('/trips/add', methods=['GET', 'POST'])
@login_required
def add_trip():
    conn = get_connection()
    cursor = conn.cursor()
    if request.method == 'POST':
        # Безопасная обработка scheduled_start
        val = request.form.get('scheduled_start', '').strip()
        if val:
            try:
                scheduled_start = datetime.strptime(val, '%Y-%m-%dT%H:%M').strftime('%Y-%m-%d %H:%M:%S')
            except ValueError:
                scheduled_start = None
        else:
            scheduled_start = None

        # Безопасная обработка trip_date
        trip_date_val = request.form.get('trip_date', '').strip()
        try:
            trip_date = datetime.strptime(trip_date_val, '%Y-%m-%d').strftime('%Y-%m-%d')
        except ValueError:
            trip_date = datetime.now().strftime('%Y-%m-%d')

        cursor.execute(
            "INSERT INTO Trips (order_id, driver_id, vehicle_id, trip_date, status, notes, scheduled_start) VALUES (?, ?, ?, ?, 'assigned', ?, ?)",
            (int(request.form['order_id']), int(request.form['driver_id']),
            int(request.form['vehicle_id']), trip_date,
            request.form['notes'], scheduled_start)
        )
        cursor.execute("UPDATE Orders SET status='assigned' WHERE id=?", (int(request.form['order_id']),))
        conn.commit()
        conn.close()
        if scheduled_start:
            session['flash_message'] = f'Рейс назначен! Автостарт: {scheduled_start}'
        else:
            session['flash_message'] = 'Рейс назначен!'
        return redirect(url_for('trips'))
    cursor.execute("SELECT id, cargo_name, weight_tons, route_id FROM Orders WHERE status='new' ORDER BY order_date")
    orders_list = cursor.fetchall()
    cursor.execute("SELECT id, full_name, license_category FROM Drivers WHERE status='available' ORDER BY full_name")
    drivers_list = cursor.fetchall()
    cursor.execute("SELECT id, brand, model, plate_number, capacity_tons, min_license FROM Vehicles WHERE status='available' ORDER BY brand")
    vehicles_list = cursor.fetchall()
    conn.close()
    return render_template('trip_form.html', orders=orders_list, drivers=drivers_list,
                           vehicles=vehicles_list, active_page='trips')

@app.route('/trips/delete/<int:id>')
@admin_required
def delete_trip(id):
    conn = get_connection()
    cursor = conn.cursor()
    # Освобождаем водителя и машину если рейс был активным
    cursor.execute("SELECT driver_id, vehicle_id, status FROM Trips WHERE id=?", (id,))
    trip = cursor.fetchone()
    if trip and trip[2] in ('assigned', 'in_progress'):
        cursor.execute("UPDATE Drivers SET status='available' WHERE id=?", (int(trip[0]),))
        cursor.execute("UPDATE Vehicles SET status='available' WHERE id=?", (int(trip[1]),))
        cursor.execute("UPDATE Orders SET status='new' WHERE id=(SELECT order_id FROM Trips WHERE id=?)", (id,))
    cursor.execute("DELETE FROM Trips WHERE id=?", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Рейс удалён.'
    return redirect(url_for('trips'))

@app.route('/trips/start/<int:id>')
@login_required
def start_trip(id):
    # Водитель может начинать только свой рейс
    if session.get('role') == 'driver':
        conn_check = get_connection()
        c = conn_check.cursor()
        c.execute("SELECT d.id FROM Drivers d WHERE d.full_name=?", (session['full_name'],))
        driver = c.fetchone()
        conn_check.close()
        if not driver:
            session['flash_message'] = 'Водитель не найден в системе.'
            session['flash_type'] = 'error'
            return redirect(url_for('driver_dashboard'))
        # Проверяем что рейс принадлежит этому водителю
        conn_check2 = get_connection()
        c2 = conn_check2.cursor()
        c2.execute("SELECT id FROM Trips WHERE id=? AND driver_id=?", (id, driver[0]))
        owned = c2.fetchone()
        conn_check2.close()
        if not owned:
            session['flash_message'] = 'Нет прав для запуска этого рейса.'
            session['flash_type'] = 'error'
            return redirect(url_for('driver_dashboard'))
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("""
        SELECT r.distance_km FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        WHERE t.id = ?
    """, (id,))
    route = cursor.fetchone()
    estimated_hours = round(route[0] / 60, 2) if route and route[0] else 8.0
    cursor.execute(
        "UPDATE Trips SET status='in_progress', started_at=datetime('now','localtime'), estimated_hours=? WHERE id=?",
        (estimated_hours, id)
    )
    cursor.execute("UPDATE Orders SET status='in_progress' WHERE id=(SELECT order_id FROM Trips WHERE id=?)", (id,))
    cursor.execute("UPDATE Drivers SET status='on_trip' WHERE id=(SELECT driver_id FROM Trips WHERE id=?)", (id,))
    cursor.execute("UPDATE Vehicles SET status='on_trip' WHERE id=(SELECT vehicle_id FROM Trips WHERE id=?)", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Рейс начат!'
    return redirect(url_for('trips'))

@app.route('/trips/finish/<int:id>')
@login_required
def finish_trip(id):
    conn = get_connection()
    cursor = conn.cursor()
    # Получаем расстояние для расчёта времени отдыха
    cursor.execute("""
        SELECT r.distance_km FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        WHERE t.id = ?
    """, (id,))
    route = cursor.fetchone()
    distance = route[0] if route and route[0] else 200
    # Минимум 8 часов, +1 час на каждые 100 км
    # Расчёт времени отдыха с учётом возврата и восстановления
    if distance <= 300:
        rest_hours = 18   # До 300км: уехал-вернулся + ночь
    elif distance <= 600:
        rest_hours = 24   # До 600км: полный день отдыха
    elif distance <= 1000:
        rest_hours = 30   # До 1000км: полтора дня
    else:
        rest_hours = 36   # Дальние маршруты: двое суток
    from datetime import timedelta, date
    rest_until = (datetime.now() + timedelta(hours=rest_hours)).strftime('%Y-%m-%d %H:%M:%S')

    cursor.execute("UPDATE Trips SET status='done' WHERE id=?", (id,))
    cursor.execute("UPDATE Orders SET status='done' WHERE id=(SELECT order_id FROM Trips WHERE id=?)", (id,))
    cursor.execute("UPDATE Drivers SET status='resting', rest_until=? WHERE id=(SELECT driver_id FROM Trips WHERE id=?)", (rest_until, int(id)))
    cursor.execute("UPDATE Vehicles SET status='available' WHERE id=(SELECT vehicle_id FROM Trips WHERE id=?)", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = f'Рейс завершён! Водитель отдыхает {rest_hours}ч.'
    return redirect(url_for('trips'))

@app.route('/trips/track/<int:id>')
@login_required
def track_trip(id):
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("""
        SELECT t.id, t.status, t.trip_date, t.started_at, t.estimated_hours,
               t.notes, o.cargo_name, o.weight_tons,
               d.full_name, d.phone, d.license_category,
               v.brand, v.model, v.plate_number, v.capacity_tons,
               r.origin, r.destination, r.distance_km
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Drivers d ON t.driver_id = d.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        JOIN Routes r ON o.route_id = r.id
        WHERE t.id = ?
    """, (id,))
    trip = cursor.fetchone()
    conn.close()
    if not trip:
        return redirect(url_for('trips'))
    # Передаём started_at как строку ISO формата
    started_iso = ''
    if trip[3]:
        started_iso = str(trip[3])[:19].replace(' ', 'T')
    return render_template('trip_track.html', trip=trip,
                           started_iso=started_iso,
                           active_page='trips')

# ===== API =====

@app.route('/api/distance')
@login_required
def get_distance():
    origin = request.args.get('origin', '').strip().lower()
    destination = request.args.get('destination', '').strip().lower()

    distances = {
        ('брянск', 'москва'): 380,
        ('брянск', 'санкт-петербург'): 1090,
        ('брянск', 'казань'): 1100,
        ('брянск', 'нижний новгород'): 790,
        ('брянск', 'екатеринбург'): 1960,
        ('брянск', 'новосибирск'): 3510,
        ('брянск', 'самара'): 1230,
        ('брянск', 'уфа'): 1520,
        ('брянск', 'ростов-на-дону'): 860,
        ('брянск', 'краснодар'): 1100,
        ('брянск', 'воронеж'): 430,
        ('брянск', 'пермь'): 1570,
        ('брянск', 'челябинск'): 2090,
        ('брянск', 'омск'): 2940,
        ('брянск', 'сыктывкар'): 1650,
        ('брянск', 'ярославль'): 645,
        ('брянск', 'владимир'): 565,
        ('брянск', 'тула'): 250,
        ('брянск', 'рязань'): 390,
        ('брянск', 'орёл'): 180,
        ('брянск', 'курск'): 250,
        ('брянск', 'белгород'): 370,
        ('брянск', 'липецк'): 370,
        ('брянск', 'тамбов'): 520,
        ('брянск', 'смоленск'): 240,
        ('брянск', 'калуга'): 220,
        ('брянск', 'тверь'): 530,
        ('брянск', 'иваново'): 680,
        ('брянск', 'кострома'): 750,
        ('брянск', 'вологда'): 890,
        ('брянск', 'псков'): 860,
        ('брянск', 'великий новгород'): 970,
        ('брянск', 'мурманск'): 1950,
        ('брянск', 'архангельск'): 1340,
        ('брянск', 'волгоград'): 870,
        ('брянск', 'астрахань'): 1260,
        ('брянск', 'саратов'): 870,
        ('брянск', 'пенза'): 780,
        ('брянск', 'ульяновск'): 980,
        ('брянск', 'чебоксары'): 930,
        ('брянск', 'киров'): 1250,
        ('брянск', 'ижевск'): 1430,
        ('брянск', 'тюмень'): 2260,
        ('брянск', 'красноярск'): 4280,
        ('брянск', 'иркутск'): 5320,
        ('брянск', 'хабаровск'): 8400,
        ('брянск', 'владивосток'): 8900,
    }

    dist = distances.get((origin, destination)) or distances.get((destination, origin))
    if dist:
        return jsonify({'distance': dist, 'found': True})
    return jsonify({'distance': None, 'found': False})

@app.route('/api/smart_assign')
@login_required
def smart_assign():
    order_id = request.args.get('order_id')
    if not order_id:
        return jsonify({'drivers': [], 'vehicles': [], 'warning': None})
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT weight_tons FROM Orders WHERE id=?", (order_id,))
    order = cursor.fetchone()
    if not order:
        conn.close()
        return jsonify({'drivers': [], 'vehicles': [], 'warning': None})
    weight = order[0]
    cursor.execute("""
        SELECT id, brand, model, plate_number, capacity_tons, min_license
        FROM Vehicles WHERE status='available' AND capacity_tons >= ?
        ORDER BY capacity_tons ASC
    """, (weight,))
    vehicles = cursor.fetchall()
    needed_licenses = set(v[5] for v in vehicles)
    license_priority = {'B': 1, 'C': 2, 'CE': 3}
    cursor.execute("SELECT id, full_name, license_category FROM Drivers WHERE status='available' ORDER BY full_name")
    all_drivers = cursor.fetchall()
    # Также исключаем отдыхающих водителей из подбора
    conn.close()
    min_needed = min(needed_licenses, key=lambda x: license_priority.get(x, 99)) if needed_licenses else 'CE'
    drivers = [d for d in all_drivers if license_priority.get(d[2], 0) >= license_priority.get(min_needed, 99)]
    warning = None
    if weight > 7:
        warning = f'Груз {weight} т — требуется категория CE. Доступно машин: {len(vehicles)}'
    elif weight > 1.5:
        warning = f'Груз {weight} т — требуется категория C или CE. Доступно машин: {len(vehicles)}'
    return jsonify({
        'weight': weight,
        'warning': warning,
        'drivers': [{'id': d[0], 'name': d[1], 'license': d[2]} for d in drivers],
        'vehicles': [{'id': v[0], 'name': f"{v[1]} {v[2]} ({v[3]})", 'capacity': v[4], 'license': v[5]} for v in vehicles]
    })


# ===== РОЛЬ ВОДИТЕЛЯ =====

@app.route('/driver')
@login_required
def driver_dashboard():
    if session.get('role') != 'driver':
        return redirect(url_for('dashboard'))
    conn = get_connection()
    cursor = conn.cursor()
    # Находим водителя по имени пользователя
    cursor.execute("SELECT id FROM Drivers WHERE full_name=?", (session['full_name'],))
    driver = cursor.fetchone()
    if not driver:
        conn.close()
        return render_template('driver_portal.html', current_trip=None, past_trips=[], active_page='driver')
    driver_id = driver[0]
    # Текущий рейс
    cursor.execute("""
        SELECT t.id, t.status, t.trip_date, t.started_at, t.estimated_hours,
               o.cargo_name, o.weight_tons, r.origin, r.destination, r.distance_km,
               v.brand, v.model, v.plate_number, t.scheduled_start
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        WHERE t.driver_id=? AND t.status IN ('assigned', 'in_progress')
        ORDER BY t.trip_date DESC
    """, (driver_id,))
    current_trip = cursor.fetchone()
    # Завершённые рейсы
    cursor.execute("""
        SELECT t.id, t.trip_date, o.cargo_name, r.origin, r.destination,
               t.started_at, v.brand, v.model
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        WHERE t.driver_id=? AND t.status='done'
        ORDER BY t.trip_date DESC
    """, (driver_id,))
    past_trips = cursor.fetchall()
    conn.close()
    started_iso = ''
    if current_trip and current_trip[3]:
        started_iso = str(current_trip[3])[:19].replace(' ', 'T')
    return render_template('driver_portal.html', current_trip=current_trip,
                           past_trips=past_trips, started_iso=started_iso,
                           active_page='driver')

@app.route('/driver/confirm_arrival/<int:id>')
@login_required
def confirm_arrival(id):
    if session.get('role') != 'driver':
        return redirect(url_for('dashboard'))
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("""
        SELECT r.distance_km FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        WHERE t.id = ?
    """, (id,))
    route = cursor.fetchone()
    distance = route[0] if route and route[0] else 200
    # Расчёт времени отдыха с учётом возврата и восстановления
    if distance <= 300:
        rest_hours = 18   # До 300км: уехал-вернулся + ночь
    elif distance <= 600:
        rest_hours = 24   # До 600км: полный день отдыха
    elif distance <= 1000:
        rest_hours = 30   # До 1000км: полтора дня
    else:
        rest_hours = 36   # Дальние маршруты: двое суток
    from datetime import timedelta, date
    rest_until = (datetime.now() + timedelta(hours=rest_hours)).strftime('%Y-%m-%d %H:%M:%S')

    cursor.execute("UPDATE Trips SET status='done' WHERE id=?", (id,))
    cursor.execute("UPDATE Orders SET status='done' WHERE id=(SELECT order_id FROM Trips WHERE id=?)", (id,))
    cursor.execute("UPDATE Drivers SET status='resting', rest_until=? WHERE id=(SELECT driver_id FROM Trips WHERE id=?)", (rest_until, int(id)))
    cursor.execute("UPDATE Vehicles SET status='available' WHERE id=(SELECT vehicle_id FROM Trips WHERE id=?)", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = f'Прибытие подтверждено! Отдых {rest_hours}ч.'
    return redirect(url_for('driver_dashboard'))

# ===== API ПРОДУКТЫ =====

@app.route('/api/products')
@login_required
def get_products():
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT id, name, volume_ml, strength_pct, weight_per_bottle_kg, category FROM Products ORDER BY category, name")
    products = cursor.fetchall()
    conn.close()
    return jsonify([{
        'id': p[0], 'name': p[1], 'volume_ml': p[2],
        'strength': p[3], 'weight_per_bottle': p[4], 'category': p[5]
    } for p in products])



# ===== ОТЧЁТЫ =====

@app.route('/reports')
@login_required
def reports():
    if session.get('role') == 'driver':
        return redirect(url_for('driver_dashboard'))
    conn = get_connection()
    cursor = conn.cursor()

    date_from = request.args.get('date_from', '')
    date_to = request.args.get('date_to', '')
    status_filter = request.args.get('status', '')

    # Базовый запрос
    where = "WHERE 1=1"
    params = []
    if date_from:
        where += " AND t.trip_date >= ?"
        params.append(date_from)
    if date_to:
        where += " AND t.trip_date <= ?"
        params.append(date_to)
    if status_filter:
        where += " AND t.status = ?"
        params.append(status_filter)
    params = tuple(params)  # SQLite requires tuple

    cursor.execute(f"""
        SELECT t.id, t.trip_date, t.status,
               d.full_name, v.brand || ' ' || v.model, v.plate_number,
               o.cargo_name, o.weight_tons,
               r.origin, r.destination, r.distance_km,
               t.started_at, t.estimated_hours
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Drivers d ON t.driver_id = d.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        JOIN Routes r ON o.route_id = r.id
        {where}
        ORDER BY t.trip_date DESC
    """, params)
    trips = cursor.fetchall()

    # Статистика
    cursor.execute(f"""
        SELECT
            COUNT(*) as total,
            SUM(CASE WHEN t.status='done' THEN 1 ELSE 0 END) as done,
            SUM(CASE WHEN t.status='in_progress' THEN 1 ELSE 0 END) as active,
            SUM(CASE WHEN t.status='cancelled' THEN 1 ELSE 0 END) as cancelled,
            SUM(IFNULL(r.distance_km, 0)) as total_km,
            SUM(IFNULL(o.weight_tons, 0)) as total_weight
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        {where}
    """, params)
    stats = cursor.fetchone()

    # Топ водителей
    cursor.execute(f"""
        SELECT d.full_name,
               COUNT(*) as trips_count,
               SUM(IFNULL(r.distance_km, 0)) as total_km
        FROM Trips t
        JOIN Drivers d ON t.driver_id = d.id
        JOIN Orders o ON t.order_id = o.id
        JOIN Routes r ON o.route_id = r.id
        {where} AND t.status='done'
        GROUP BY d.full_name
        ORDER BY trips_count DESC
    """, params)
    top_drivers = cursor.fetchall()

    # Рейсы по месяцам для графика
    cursor.execute("""
        SELECT strftime('%Y-%m', trip_date) as month, COUNT(*) as cnt
        FROM Trips
        WHERE status='done'
        GROUP BY strftime('%Y-%m', trip_date)
        ORDER BY month
    """)
    monthly = cursor.fetchall()

    conn.close()
    # Конвертируем в простые списки для JSON сериализации в шаблоне
    monthly_list = [[str(m[0]), int(m[1])] for m in monthly]
    top_drivers_list = [[d[0], int(d[1]), float(d[2])] for d in top_drivers]
    trips_list = [list(t) for t in trips]
    stats_list = [v if v is not None else 0 for v in stats] if stats else [0,0,0,0,0,0]
    return render_template('reports.html',
                           trips=trips_list, stats=stats_list,
                           top_drivers=top_drivers_list,
                           monthly=monthly_list,
                           date_from=date_from, date_to=date_to,
                           status_filter=status_filter,
                           active_page='reports')

@app.route('/reports/export')
@login_required
def export_excel():
    if session.get('role') == 'driver':
        return redirect(url_for('driver_dashboard'))
    import openpyxl
    from openpyxl.styles import Font, PatternFill, Alignment, Border, Side
    from flask import make_response
    import io

    date_from = request.args.get('date_from', '')
    date_to = request.args.get('date_to', '')
    status_filter = request.args.get('status', '')

    conn = get_connection()
    cursor = conn.cursor()
    where = "WHERE 1=1"
    params = []
    if date_from:
        where += " AND t.trip_date >= ?"
        params.append(date_from)
    if date_to:
        where += " AND t.trip_date <= ?"
        params.append(date_to)
    if status_filter:
        where += " AND t.status = ?"
        params.append(status_filter)

    cursor.execute(f"""
        SELECT t.id, t.trip_date, t.status,
               d.full_name, v.brand || ' ' || v.model, v.plate_number,
               o.cargo_name, o.weight_tons,
               r.origin, r.destination, r.distance_km
        FROM Trips t
        JOIN Orders o ON t.order_id = o.id
        JOIN Drivers d ON t.driver_id = d.id
        JOIN Vehicles v ON t.vehicle_id = v.id
        JOIN Routes r ON o.route_id = r.id
        {where}
        ORDER BY t.trip_date DESC
    """, tuple(params))
    trips = cursor.fetchall()
    conn.close()

    wb = openpyxl.Workbook()
    ws = wb.active
    ws.title = "Отчёт по рейсам"

    # Заголовок
    ws.merge_cells('A1:K1')
    ws['A1'] = 'ООО «КУЛЬТУРА» — Отчёт по транспортным рейсам'
    ws['A1'].font = Font(name='Arial', bold=True, size=14, color='FFFFFF')
    ws['A1'].fill = PatternFill('solid', fgColor='26215C')
    ws['A1'].alignment = Alignment(horizontal='center', vertical='center')
    ws.row_dimensions[1].height = 30

    # Дата формирования
    ws.merge_cells('A2:K2')
    ws['A2'] = f'Сформирован: {datetime.now().strftime("%d.%m.%Y %H:%M")}'
    ws['A2'].font = Font(name='Arial', size=9, color='666666')
    ws['A2'].alignment = Alignment(horizontal='center')

    # Заголовки колонок
    headers = ['№', 'Дата', 'Статус', 'Водитель', 'Транспорт',
               'Гос. номер', 'Груз', 'Вес (т)', 'Откуда', 'Куда', 'Расстояние (км)']
    header_fill = PatternFill('solid', fgColor='534AB7')
    thin = Side(style='thin', color='CCCCCC')
    border = Border(left=thin, right=thin, top=thin, bottom=thin)

    for col, h in enumerate(headers, 1):
        cell = ws.cell(row=4, column=col, value=h)
        cell.font = Font(name='Arial', bold=True, size=10, color='FFFFFF')
        cell.fill = header_fill
        cell.alignment = Alignment(horizontal='center', vertical='center', wrap_text=True)
        cell.border = border
    ws.row_dimensions[4].height = 20

    # Статусы на русском
    status_map = {'done': 'Выполнен', 'in_progress': 'В пути',
                  'assigned': 'Назначен', 'cancelled': 'Отменён', 'new': 'Новый'}
    status_colors = {'done': 'EAF3DE', 'in_progress': 'FAEEDA',
                     'assigned': 'EEEDFE', 'cancelled': 'FCEBEB'}

    for row_idx, t in enumerate(trips, 5):
        row_fill = PatternFill('solid', fgColor='F8F8FF' if row_idx % 2 == 0 else 'FFFFFF')
        values = [t[0], str(t[1]), status_map.get(t[2], t[2]),
                  t[3], t[4], t[5], t[6], t[7], t[8], t[9], t[10]]
        for col, val in enumerate(values, 1):
            cell = ws.cell(row=row_idx, column=col, value=val)
            cell.font = Font(name='Arial', size=10)
            cell.border = border
            cell.alignment = Alignment(vertical='center', wrap_text=True)
            if col == 3:
                sc = status_colors.get(t[2], 'FFFFFF')
                cell.fill = PatternFill('solid', fgColor=sc)
                cell.alignment = Alignment(horizontal='center', vertical='center')
            else:
                cell.fill = row_fill
        ws.row_dimensions[row_idx].height = 16

    # Ширина колонок
    col_widths = [5, 12, 12, 25, 20, 14, 30, 9, 15, 15, 14]
    for i, w in enumerate(col_widths, 1):
        ws.column_dimensions[chr(64+i)].width = w

    # Итог внизу
    last = len(trips) + 5
    ws.merge_cells(f'A{last}:G{last}')
    ws[f'A{last}'] = f'Итого рейсов: {len(trips)}'
    ws[f'A{last}'].font = Font(name='Arial', bold=True, size=10)
    ws[f'A{last}'].fill = PatternFill('solid', fgColor='EEEDFE')

    total_km = sum(t[10] or 0 for t in trips)
    ws[f'K{last}'] = f'{total_km:.0f} км'
    ws[f'K{last}'].font = Font(name='Arial', bold=True, size=10)
    ws[f'K{last}'].fill = PatternFill('solid', fgColor='EEEDFE')

    output = io.BytesIO()
    wb.save(output)
    output.seek(0)

    filename = f"report_{datetime.now().strftime('%Y%m%d_%H%M')}.xlsx"
    response = make_response(output.getvalue())
    response.headers['Content-Type'] = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
    response.headers['Content-Disposition'] = f'attachment; filename={filename}'
    return response


@app.route('/trips/cancel/<int:id>')
@login_required
def cancel_trip(id):
    conn = get_connection()
    cursor = conn.cursor()
    cursor.execute("SELECT driver_id, vehicle_id, status FROM Trips WHERE id=?", (id,))
    trip = cursor.fetchone()
    if trip and trip[2] in ('assigned', 'in_progress'):
        cursor.execute("UPDATE Drivers SET status='available' WHERE id=?", (int(trip[0]),))
        cursor.execute("UPDATE Vehicles SET status='available' WHERE id=?", (int(trip[1]),))
        cursor.execute("UPDATE Orders SET status='new' WHERE id=(SELECT order_id FROM Trips WHERE id=?)", (id,))
    cursor.execute("UPDATE Trips SET status='cancelled' WHERE id=?", (id,))
    conn.commit()
    conn.close()
    session['flash_message'] = 'Рейс отменён.'
    session['flash_type'] = 'error'
    return redirect(url_for('trips'))

if __name__ == '__main__':
    import os
    port = int(os.environ.get('PORT', 5000))
    app.run(host='0.0.0.0', port=port, debug=False)
