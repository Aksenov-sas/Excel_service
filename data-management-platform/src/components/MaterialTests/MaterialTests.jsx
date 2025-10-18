import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import ApiClient from '../../utils/api';
import '../../styles/components.css';

const MaterialTests = () => {
    const [tests, setTests] = useState([]);
    const [loading, setLoading] = useState(true);
    const [newTest, setNewTest] = useState({
        sample: '',
        strength: '',
        temperature: '',
        result: ''
    });
    const [errors, setErrors] = useState({});
    const navigate = useNavigate();

    useEffect(() => {
        loadTests();
    }, []);

    const loadTests = async () => {
        try {
            // Загружаем данные из специальной таблицы испытаний материалов
            const response = await ApiClient.getMaterialTests();
            setTests(response.tests || []);
        } catch (error) {
            console.error('Failed to load tests:', error);
            setTests([]);
        } finally {
            setLoading(false);
        }
    };

    const validateTest = (test) => {
        const newErrors = {};

        // Проверка Образца (текст)
        if (!test.sample || test.sample.trim() === '') {
            newErrors.sample = 'Образец обязателен';
        } else if (test.sample.length > 100) {
            newErrors.sample = 'Образец слишком длинный';
        }

        // Проверка Предела прочности (число)
        if (!test.strength || test.strength === '') {
            newErrors.strength = 'Предел прочности обязателен';
        } else if (isNaN(test.strength) || Number(test.strength) < 0) {
            newErrors.strength = 'Предел прочности должен быть положительным числом';
        }

        // Проверка Температуры (число)
        if (!test.temperature || test.temperature === '') {
            newErrors.temperature = 'Температура обязательна';
        } else if (isNaN(test.temperature)) {
            newErrors.temperature = 'Температура должна быть числом';
        }

        // Проверка Результата (OK или Сломан)
        if (!test.result || test.result === '') {
            newErrors.result = 'Результат обязателен';
        } else if (!['OK', 'Сломан'].includes(test.result)) {
            newErrors.result = 'Результат должен быть "OK" или "Сломан"';
        }

        return newErrors;
    };

    const handleInputChange = (e) => {
        const { name, value } = e.target;
        setNewTest(prev => ({
            ...prev,
            [name]: value
        }));

        // Очистить ошибку при изменении поля
        if (errors[name]) {
            setErrors(prev => ({
                ...prev,
                [name]: ''
            }));
        }
    };

    const handleSubmit = async (e) => {
        e.preventDefault();

        const newErrors = validateTest(newTest);
        setErrors(newErrors);

        if (Object.keys(newErrors).length === 0) {
            try {
                // Подготовим данные для отправки
                const testData = {
                    sample: newTest.sample,
                    strength: parseFloat(newTest.strength),
                    temperature: parseFloat(newTest.temperature),
                    result: newTest.result
                };

                // Отправляем данные на бэкенд
                await ApiClient.saveMaterialTest(testData);
                
                // После успешного сохранения перезагружаем тесты
                loadTests();
                
                // Сбросить форму
                setNewTest({
                    sample: '',
                    strength: '',
                    temperature: '',
                    result: ''
                });

                alert('Тест успешно добавлен!');
            } catch (error) {
                console.error('Failed to add test:', error);
                alert('Ошибка при добавлении теста: ' + error.message);
            }
        }
    };

    const handleBack = () => {
        navigate('/data-management');
    };

    return (
        <div className="page-content">
            <header className="page-header">
                <h1>Испытания материалов</h1>
                <p>Жёсткая структура: Образец, Предел прочности, Температура, Результат</p>
            </header>

            <div className="material-tests-container">
                <button className="btn-secondary" onClick={handleBack} style={{marginBottom: '20px'}}>
                    Назад
                </button>

                <div className="management-card">
                    <h3>➕ Добавить испытание</h3>
                    <form onSubmit={handleSubmit} className="material-test-form">
                        <div className="form-row">
                            <div className="form-group">
                                <label>Образец *</label>
                                <input
                                    type="text"
                                    name="sample"
                                    value={newTest.sample}
                                    onChange={handleInputChange}
                                    className={errors.sample ? 'error' : ''}
                                    placeholder="Название образца"
                                />
                                {errors.sample && <span className="error-message">{errors.sample}</span>}
                            </div>

                            <div className="form-group">
                                <label>Предел прочности, МПа *</label>
                                <input
                                    type="number"
                                    name="strength"
                                    value={newTest.strength}
                                    onChange={handleInputChange}
                                    className={errors.strength ? 'error' : ''}
                                    placeholder="Значение в МПа"
                                    step="0.01"
                                />
                                {errors.strength && <span className="error-message">{errors.strength}</span>}
                            </div>
                        </div>

                        <div className="form-row">
                            <div className="form-group">
                                <label>Температура, °C *</label>
                                <input
                                    type="number"
                                    name="temperature"
                                    value={newTest.temperature}
                                    onChange={handleInputChange}
                                    className={errors.temperature ? 'error' : ''}
                                    placeholder="Температура в °C"
                                    step="0.01"
                                />
                                {errors.temperature && <span className="error-message">{errors.temperature}</span>}
                            </div>

                            <div className="form-group">
                                <label>Результат *</label>
                                <select
                                    name="result"
                                    value={newTest.result}
                                    onChange={handleInputChange}
                                    className={errors.result ? 'error' : ''}
                                >
                                    <option value="">Выберите результат</option>
                                    <option value="OK">OK</option>
                                    <option value="Сломан">Сломан</option>
                                </select>
                                {errors.result && <span className="error-message">{errors.result}</span>}
                            </div>
                        </div>

                        <button type="submit" className="btn-primary">Добавить испытание</button>
                    </form>
                </div>

                <div className="management-card">
                    <h3>📊 Существующие испытания</h3>
                    {loading ? (
                        <p>Loading tests...</p>
                    ) : tests.length > 0 ? (
                        <div className="table-data-container">
                            <table className="data-table">
                                <thead>
                                    <tr>
                                        <th>Образец</th>
                                        <th>Предел прочности, МПа</th>
                                        <th>Температура, °C</th>
                                        <th>Результат</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {tests.map((test, index) => (
                                        <tr key={test.id || index}>
                                            <td>{test.sample}</td>
                                            <td>{test.strength}</td>
                                            <td>{test.temperature}</td>
                                            <td>{test.result}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    ) : (
                        <p>Нет записанных испытаний. Добавьте первое испытание выше.</p>
                    )}
                </div>
            </div>
        </div>
    );
};

export default MaterialTests;