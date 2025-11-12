# Contributing to CloudLink Mini

Thank you for your interest in contributing! This document provides guidelines for contributing to the project.

## Getting Started

1. **Fork the repository**
2. **Clone your fork:**
   ```bash
   git clone https://github.com/yourusername/cloudlink-mini.git
   cd cloudlink-mini
   ```
3. **Set up development environment:**
   ```bash
   ./deploy.sh
   ```

## Development Workflow

### Making Changes

1. **Create a feature branch:**
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes** following the code style guidelines below

3. **Test your changes:**
   ```bash
   chmod +x test-workflow.sh
   ./test-workflow.sh
   ```

4. **Commit with descriptive messages:**
   ```bash
   git commit -m "feat: add bandwidth measurement task"
   ```

5. **Push to your fork:**
   ```bash
   git push origin feature/your-feature-name
   ```

6. **Create a Pull Request**

## Code Style

### Python (Agent & Lambda)
- Follow PEP 8
- Use type hints where possible
- Maximum line length: 100 characters
- Use docstrings for functions and classes
- Format with `black`:
  ```bash
  pip install black
  black agent/ backend/functions/
  ```

### TypeScript (Dashboard)
- Follow ESLint rules
- Use functional components with hooks
- Use TypeScript strict mode
- Format with Prettier (built into Vite)

### Infrastructure (SAM/CloudFormation)
- Use descriptive resource names
- Add comments for complex configurations
- Follow AWS best practices

## Testing

### Backend Tests
```bash
cd backend
# Add unit tests in tests/ directory
pytest tests/
```

### Agent Tests
```bash
cd agent
pytest tests/
```

### Dashboard Tests
```bash
cd dashboard
npm test
```

### Integration Tests
```bash
./test-workflow.sh
```

## Adding New Features

### New Task Type

1. **Add task handler in `agent/tasks.py`:**
   ```python
   async def task_custom(self, input_file: Path) -> Path:
       """Your custom task logic"""
       output_file = WORK_DIR / f"{input_file.stem}_output.txt"
       # Your logic here
       return output_file
   ```

2. **Update task runner in `agent/tasks.py`:**
   ```python
   if task_type == "custom":
       output_file = await self.task_custom(input_file)
   ```

3. **Update dashboard task types in `dashboard/src/types.ts`:**
   ```typescript
   export type TaskType = 'sha256' | 'resize' | 'custom'
   ```

4. **Add UI in `dashboard/src/components/CreateTaskModal.tsx`**

### New Lambda Function

1. **Create function directory:**
   ```bash
   mkdir -p backend/functions/your_function
   ```

2. **Add handler in `backend/functions/your_function/app.py`:**
   ```python
   import boto3
   import json
   
   def handler(event, context):
       # Your logic
       return {
           "statusCode": 200,
           "headers": cors_headers(),
           "body": json.dumps({"result": "success"})
       }
   ```

3. **Add to SAM template in `backend/template.yaml`:**
   ```yaml
   YourFunction:
     Type: AWS::Serverless::Function
     Properties:
       CodeUri: functions/your_function/
       Handler: app.handler
       Events:
         YourApi:
           Type: Api
           Properties:
             Path: /your-path
             Method: POST
   ```

### New Dashboard Component

1. **Create component in `dashboard/src/components/YourComponent.tsx`:**
   ```typescript
   interface YourComponentProps {
     data: YourData[]
   }
   
   export default function YourComponent({ data }: YourComponentProps) {
     return (
       <div className="bg-slate-800/50 rounded-lg p-6">
         {/* Your UI */}
       </div>
     )
   }
   ```

2. **Import and use in `App.tsx`**

## Documentation

- Update README.md for user-facing changes
- Update ARCHITECTURE.md for architectural changes
- Add inline comments for complex logic
- Update QUICKSTART.md for setup changes

## Commit Message Convention

We follow [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation changes
- `style:` Code style changes (formatting, etc.)
- `refactor:` Code refactoring
- `test:` Adding or updating tests
- `chore:` Maintenance tasks

Examples:
```
feat: add WebSocket support for real-time updates
fix: resolve mesh connection timeout issue
docs: update deployment instructions
refactor: simplify task execution logic
```

## Pull Request Guidelines

### Before Submitting

- [ ] Code follows style guidelines
- [ ] Tests pass locally
- [ ] Documentation is updated
- [ ] Commit messages are descriptive
- [ ] No merge conflicts

### PR Description Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
How has this been tested?

## Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex code
- [ ] Documentation updated
- [ ] Tests added/updated
- [ ] No new warnings
```

## Issue Reporting

### Bug Reports

Include:
- Clear description of the bug
- Steps to reproduce
- Expected vs actual behavior
- Environment (OS, Python version, Node version)
- Error messages and logs
- Screenshots if applicable

### Feature Requests

Include:
- Clear description of the feature
- Use case and motivation
- Proposed implementation (optional)
- Alternative solutions considered

## Code Review Process

1. Maintainers will review PRs within 3-5 days
2. Address review feedback
3. Once approved, maintainers will merge
4. PRs may be closed if inactive for 30 days

## Community Guidelines

- Be respectful and inclusive
- Provide constructive feedback
- Help others learn and grow
- Follow the [Code of Conduct](CODE_OF_CONDUCT.md)

## Questions?

- Open a [GitHub Discussion](https://github.com/yourusername/cloudlink-mini/discussions)
- Join our [Discord](https://discord.gg/cloudlink) (if applicable)
- Email: support@cloudlink.example.com (if applicable)

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to CloudLink Mini! 🚀
