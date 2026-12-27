! G1: translates to A2 the part of Go in which g2.go is written. Written in the Fortran of F0, on top of first_stage.f90.
!
! In this Go there are int, bool and string, constants, arrays of int outside of functions, functions with at most one result, if,
! for with a condition or with three parts, return, := = += -= ++ -- and all operators but | ^ &^ and the minus of a single value.
! A string is an argument or a constant. Its bytes are read as int(s[i]). A name inside a function has one meaning at a time.
! Everything else is rejected. Every index, every division and every shift is checked while the program runs.
!
! Arguments are pushed from left to right. A string is pushed as its address, then its length.
program g1
  use first_stage
  implicit none

  ! The words of the language and the functions of the host, in the order of enter_words
  integer, parameter :: w_package = 1, w_const = 2, w_var = 3, w_func = 4, w_if = 5, w_else = 6, w_for = 7, w_return = 8
  integer, parameter :: w_iota = 9, w_len = 10, w_true = 11, w_false = 12, w_int = 13, w_string = 15
  integer, parameter :: w_get_byte = 16, w_put_byte = 17, w_put_error_byte = 18, w_stop = 19

  integer, parameter :: t_none = 0, t_int = 1, t_bool = 2, t_string = 3, t_byte = 4
  integer :: x_type                              ! of the expression. A string: address in t0, length in t1

  ! What a name means outside of functions, and in the present function, where place 0 means nothing
  integer, parameter :: c_constant = 1, c_variable = 2, c_array = 3, c_function = 4
  integer :: class(name_limit)                   ! 0 for an unknown name
  integer :: type(name_limit)                    ! of the variable or of the result
  integer :: place(name_limit)                   ! distance from t6, value of a constant, or the token behind the name of a function
  integer :: size(name_limit)                    ! elements of an array, or the arguments of a function, see signature
  integer :: local_place(name_limit)             ! distance from t7
  integer :: local_type(name_limit)
  integer :: locals, local_name(name_limit)

  integer :: globals, frame, result_type, i

  call begin()
  call enter_words('package const var func if else for return iota len true false int bool string ')
  call enter_words('get_byte put_byte put_error_byte stop ')
  call read_tokens()
  do i = 1, names
    class(i) = 0
    local_place(i) = 0
  end do
  locals = 0
  globals = 512                                  ! table of operations and memory of the runtime
  call new_function(w_get_byte, 1, t_int)
  call new_function(w_put_byte, 4 + t_int, t_none)
  call new_function(w_put_error_byte, 4 + t_int, t_none)
  call new_function(w_stop, 4 + t_int, t_none)
  call go_to(1)
  do while (kind /= k_end)
    call declaration()
  end do
  call out_line('jump memory')
  call out_line(':start')
  call out_line('call f_main')
  call out_line('set t0 0')
  call out_line('load64 t1 t6 0')
  call out_line('load64 t1 t1 20')
  call out_line('call_address t1')
  do i = 1, names                                ! now all functions are known
    if (class(i) == c_function .and. place(i) /= 0) call function_body(i)
  end do
  call out_end(globals)

contains

  ! ====== Tokens ======

  subroutine character_in_quotes(c)
    integer, intent(out) :: c
    c = source(at)
    if (c < 0 .or. c == line_end) call error('quote missing')
    at = at + 1
    if (c /= ichar('\')) return
    c = source(at)
    at = at + 1
    if (c == ichar('n')) then
      c = line_end
    else if (c /= ichar('\') .and. c /= quote .and. c /= ichar('"')) then
      call error('unknown character')
    end if
  end subroutine character_in_quotes

  subroutine read_character()
    integer :: c
    at = at + 1
    call character_in_quotes(c)
    if (source(at) /= quote) call error('quote missing')
    at = at + 1
    call add_token(k_number, c)
  end subroutine read_character

  subroutine read_text()                         ! its characters without \ replace it in the source
    integer :: first, last, c, name
    at = at + 1
    first = at
    last = at - 1
    do while (source(at) /= ichar('"'))
      call character_in_quotes(c)
      last = last + 1
      source(last) = c
    end do
    at = at + 1
    call keep(first, last, name)
    call add_token(k_text, name)
  end subroutine read_text

  subroutine end_line()                          ! a semicolon if the last token of the line can end a statement
    if (tokens > 0) then
      call go_to(tokens)
      if (kind == k_number .or. kind == k_text .or. kind == k_name .and. value >= w_return .or. is(')') .or. is(']') &
        .or. is('}') .or. is('++') .or. is('--')) call add_token(ichar(';') + 256, 0)
      line = token_line(tokens)
    end if
  end subroutine end_line

  subroutine read_tokens()
    integer :: c, lines
    call read_source()
    c = source(at)
    lines = 1
    do while (c >= 0)
      line = lines
      if (c == ichar(' ') .or. c == 9) then
        at = at + 1
      else if (c == line_end) then
        call end_line()
        lines = lines + 1
        at = at + 1
      else if (is_digit(c)) then
        if (c == ichar('0') .and. is_digit(source(at + 1))) call error('unknown number')
        call read_number()
      else if (is_letter(c)) then
        call read_name()
      else if (c == quote) then
        call read_character()
      else if (c == ichar('"')) then
        call read_text()
      else if (c == ichar('/') .and. source(at + 1) == ichar('/')) then
        call skip_line()
      else
        call read_symbol('== != <= >= := += -= && || << >> ++ -- ')
      end if
      c = source(at)
    end do
    call add_token(k_end, 0)
  end subroutine read_tokens

  subroutine take_name(name)                     ! a name that is no word of the language
    integer, intent(out) :: name
    if (kind /= k_name .or. value <= w_string) call error('name expected')
    name = value
    call next_token()
  end subroutine take_name

  ! ====== Expressions ======

  subroutine needs(wanted)                       ! the expression has to be of this type
    integer, intent(in) :: wanted
    if (x_type /= wanted) call error('wrong type')
  end subroutine needs

  recursive subroutine expression(wanted)
    integer, intent(in) :: wanted
    call binary(1)
    call needs(wanted)
  end subroutine expression

  recursive subroutine in_parentheses(wanted)
    integer, intent(in) :: wanted
    call expect('(')
    call expression(wanted)
    call expect(')')
  end subroutine in_parentheses

  recursive subroutine element(name)             ! the address of name[index] in t0, x_type = type of the element
    integer, intent(in) :: name
    call expect('[')
    call expression(t_int)
    call expect(']')
    if (local_place(name) /= 0) then
      if (local_type(name) /= t_string) call error('no array')
      call out_signed('load64 t1 t7 ', local_place(name) - 8)
      call out_check('jump_outside t0 t1 c')
      call out_signed('load64 t1 t7 ', local_place(name))
      x_type = t_byte
    else
      if (class(name) /= c_array) call error('no array')
      call out_number('set t1 ', size(name))
      call out_check('jump_outside t0 t1 c')
      call out_line('set t1 3')
      call out_line('shift_left t0 t1')
      call out_number('add_number t0 ', place(name))
      call out_line('copy t1 t6')
    end if
    call out_line('add t0 t1')
  end subroutine element

  recursive subroutine arguments(name)           ! of a call
    integer, intent(in) :: name
    integer :: signature, bytes
    signature = 1                                ! four times the one before, plus the type of the argument
    bytes = 0
    call expect('(')
    call take(')')
    do while (.not. taken)
      if (signature > 250000000) call error('too many arguments')
      call binary(1)
      call out_line('push t0')
      bytes = bytes + 8
      if (x_type == t_string) then
        call out_line('push t1')
        bytes = bytes + 8
      end if
      signature = 4*signature + x_type
      if (.not. is(')')) call expect(',')
      call take(')')
    end do
    if (local_place(name) /= 0 .or. class(name) /= c_function) call error('no function')
    if (signature /= size(name)) call error('wrong arguments')
    call out_name('call f_', name)
    call out_number('drop ', bytes)
    x_type = type(name)
  end subroutine arguments

  subroutine variable(name)                      ! or a constant
    integer, intent(in) :: name
    if (local_place(name) /= 0) then
      call out_signed('load64 t0 t7 ', local_place(name))
      x_type = local_type(name)
      if (x_type == t_string) call out_signed('load64 t1 t7 ', local_place(name) - 8)
    else if (class(name) == c_constant) then
      call out_number('set t0 ', place(name))
      x_type = t_int
    else if (class(name) == c_variable) then
      call out_number('load64 t0 t6 ', place(name))
      x_type = type(name)
    else
      call error('unknown name')
    end if
  end subroutine variable

  recursive subroutine primary()
    integer :: name, word
    word = 0
    if (kind == k_name .and. value <= w_string) word = value
    if (kind == k_number) then
      call out_number('set t0 ', value)
      call next_token()
      x_type = t_int
    else if (kind == k_text) then
      call out_text(value, '')
      x_type = t_string
      call next_token()
    else if (is('(')) then
      call next_token()
      call binary(1)
      call expect(')')
    else if (word == w_true .or. word == w_false) then
      call out_number('set t0 ', w_false - word)
      call next_token()
      x_type = t_bool
    else if (word == w_len) then
      call next_token()
      call in_parentheses(t_string)
      call out_line('copy t0 t1')
      x_type = t_int
    else if (word == w_int) then
      call next_token()
      call in_parentheses(t_byte)
      x_type = t_int
    else
      call take_name(name)
      if (is('(')) then
        call arguments(name)
      else if (is('[')) then
        call element(name)
        if (x_type == t_byte) call out_line('load8 t0 t0 0')
        if (x_type == t_int) call out_line('load64 t0 t0 0')
      else
        call variable(name)
      end if
    end if
  end subroutine primary

  recursive subroutine unary()
    if (is('!')) then
      call next_token()
      call unary()
      call needs(t_bool)
      call out_zero()
    else
      call primary()
    end if
  end subroutine unary

  pure function level() result(r)                     ! of the operator that stands here, 0 if there is none
    integer :: r
    r = 0
    if (is('||')) r = 1
    if (is('&&')) r = 2
    if (is('==') .or. is('!=')) r = 3
    if (is('<') .or. is('>') .or. is('<=') .or. is('>=')) r = 3
    if (is('+') .or. is('-')) r = 4
    if (is('*') .or. is('/') .or. is('%')) r = 5
    if (is('&') .or. is('<<') .or. is('>>')) r = 5
  end function level

  recursive subroutine binary(least)             ! operators of this level and higher ones
    integer, intent(in) :: least
    integer :: operator, present, label
    call unary()
    present = level()
    do while (present >= least)
      operator = kind
      call next_token()
      if (present <= 2) then                     ! && and ||: the right side only if the left one does not decide
        call needs(t_bool)
        call new_label(label)
        if (present == 1) call out('jump_is_not')
        if (present == 2) call out('jump_is')
        call out_number(' t0 0 l', label)
        call binary(present + 1)
        call needs(t_bool)
        call out_number(':l', label)
      else
        call needs(t_int)
        call out_line('push t0')
        call binary(present + 1)
        call needs(t_int)
        call out_line('copy t1 t0')
        call out_line('pop t0')
        call out_operator(operator)
        if (present == 3) x_type = t_bool
      end if
      present = level()
      if (present == 0) return
    end do
  end subroutine binary

  ! ====== Statements ======

  subroutine new_local(name, its_place, its_type)
    integer, intent(in) :: name, its_place, its_type
    if (local_place(name) /= 0) call error('name used twice')
    local_place(name) = its_place
    local_type(name) = its_type
    locals = locals + 1
    local_name(locals) = name
  end subroutine new_local

  subroutine leave_scope(count)                  ! only the first names of the function stay known
    integer, intent(in) :: count
    do while (locals > count)
      local_place(local_name(locals)) = 0
      locals = locals - 1
    end do
  end subroutine leave_scope

  recursive subroutine assignment(name)          ! to a variable
    integer, intent(in) :: name
    integer :: operator, wanted
    operator = kind
    if (is(':=')) then
      call next_token()
      call binary(1)
      if (x_type /= t_int .and. x_type /= t_bool) call error('a single value expected')
      frame = frame + 8
      call new_local(name, -frame, x_type)
    else
      call variable(name)
      wanted = x_type
      if (wanted == t_string .or. local_place(name) == 0 .and. class(name) /= c_variable) call error('no variable on the left')
      if (is('=')) then
        call next_token()
        call expression(wanted)
      else
        if (.not. is('+=') .and. .not. is('-=') .and. .not. is('++') .and. .not. is('--')) call error('assignment expected')
        call needs(t_int)
        call out_line('push t0')
        call next_token()
        if (operator/256 - 1 == ichar('=')) then
          call expression(t_int)
        else
          call out_line('set t0 1')
        end if
        call out_line('copy t1 t0')
        call out_line('pop t0')
        call out_operator(mod(operator, 256) + 256)
      end if
    end if
    if (local_place(name) /= 0) then
      call out_signed('store64 t0 t7 ', local_place(name))
    else
      call out_number('store64 t0 t6 ', place(name))
    end if
  end subroutine assignment

  recursive subroutine simple_statement()        ! a call or an assignment
    integer :: name
    call take_name(name)
    if (is('(')) then
      call arguments(name)
    else if (is('[')) then
      call element(name)
      call needs(t_int)
      call expect('=')
      call out_line('push t0')
      call expression(t_int)
      call out_line('pop t1')
      call out_line('store64 t0 t1 0')
    else
      call assignment(name)
    end if
  end subroutine simple_statement

  recursive subroutine condition(label)          ! jumps if it is false
    integer, intent(in) :: label
    call expression(t_bool)
    call out_number('jump_is t0 0 l', label)
  end subroutine condition

  recursive subroutine if_statement()
    integer :: other, behind
    call new_label(other)
    call new_label(behind)
    call condition(other)
    call block()
    call out_number('jump l', behind)
    call out_number(':l', other)
    call take_word(w_else)
    if (taken) then
      call take_word(w_if)
      if (taken) then
        call if_statement()
      else
        call block()
      end if
    end if
    call out_number(':l', behind)
  end subroutine if_statement

  recursive subroutine for_statement()           ! the last of three parts stands before the block and is reached by a jump
    integer :: top, step, body, behind, count
    count = locals
    call new_label(top)
    call new_label(behind)
    step = top
    if (token_kind(token + 1) == ichar(':') + 256 + 256*ichar('=')) then
      call new_label(step)
      call new_label(body)
      call simple_statement()
      call expect(';')
    end if
    call out_number(':l', top)
    call condition(behind)
    if (step /= top) then
      call expect(';')
      call out_number('jump l', body)
      call out_number(':l', step)
      call simple_statement()
      call out_number('jump l', top)
      call out_number(':l', body)
    end if
    call block()
    call out_number('jump l', step)
    call out_number(':l', behind)
    call leave_scope(count)
  end subroutine for_statement

  recursive subroutine statement()
    integer :: word
    word = 0
    if (kind == k_name .and. value <= w_string) word = value
    if (word /= 0) call next_token()
    if (word == w_if) then
      call if_statement()
    else if (word == w_for) then
      call for_statement()
    else if (word == w_return) then
      if (result_type /= t_none) call expression(result_type)
      call out_leave()
    else if (word /= 0) then
      call error('statement expected')
    else
      call simple_statement()
    end if
  end subroutine statement

  recursive subroutine block()
    integer :: count
    count = locals
    call expect('{')
    call take('}')
    do while (.not. taken)
      call statement()
      if (.not. is('}')) call expect(';')
      call take('}')
    end do
    call leave_scope(count)
  end subroutine block

  ! ====== Declarations ======

  subroutine take_type(t)                        ! t = t_none if no type stands here
    integer, intent(out) :: t
    t = t_none
    if (kind /= k_name .or. value < w_int .or. value > w_string) return
    t = value - w_int + t_int
    call next_token()
  end subroutine take_type

  subroutine new_global(name, its_class, its_place)
    integer, intent(in) :: name, its_class, its_place
    if (class(name) /= 0) call error('name used twice')
    class(name) = its_class
    place(name) = its_place
  end subroutine new_global

  subroutine constant(n)
    integer, intent(out) :: n
    n = value
    if (kind == k_name) then
      if (class(value) /= c_constant) call error('constant expected')
      n = place(value)
    else if (kind /= k_number) then
      call error('constant expected')
    end if
    call next_token()
  end subroutine constant

  subroutine constants()                         ! ( A = 5, one in each line, or A = iota, then names that count on )
    integer :: name, n, count
    logical :: counting
    count = 0
    counting = .false.
    call expect('(')
    call take(')')
    do while (.not. taken)
      call take_name(name)
      call take('=')
      if (taken) then
        counting = is_word(w_iota)
        if (.not. counting) call constant(n)
        if (counting) call next_token()
      else if (.not. counting) then
        call error('value expected')
      end if
      if (counting) n = count
      call new_global(name, c_constant, n)
      count = count + 1
      call expect(';')
      call take(')')
    end do
  end subroutine constants

  subroutine variables()                         ! outside of functions
    integer :: name, elements, t, i
    locals = 0
    taken = .true.
    do while (taken)                        ! the names wait for their type
      call take_name(name)
      locals = locals + 1
      call limit(locals, name_limit)
      local_name(locals) = name
      call take(',')
    end do
    elements = 0
    call take('[')
    if (taken) then
      call constant(elements)
      call expect(']')
      if (elements < 1 .or. elements > 50000000) call error('unknown length')
    end if
    call take_type(t)
    if (t == t_none .or. t == t_string .or. elements > 0 .and. t /= t_int) call error('unknown type')
    do i = 1, locals
      name = local_name(i)
      call new_global(name, c_variable, globals)
      type(name) = t
      size(name) = elements
      globals = globals + 8
      if (elements > 0) then
        class(name) = c_array
        globals = globals + 8*(elements - 1)
      end if
      if (globals > 1000000000) call error('too many bytes of variables')
    end do
    locals = 0
  end subroutine variables

  subroutine new_function(name, signature, its_result)
    integer, intent(in) :: name, signature, its_result
    call new_global(name, c_function, 0)
    size(name) = signature
    type(name) = its_result
  end subroutine new_function

  subroutine head(signature, its_result)         ! (n int, s string) int. The arguments become local names
    integer, intent(out) :: signature, its_result
    integer :: name, t, i, bytes
    signature = 1
    call expect('(')
    call take(')')
    do while (.not. taken)
      if (signature > 250000000) call error('too many arguments')
      call take_name(name)
      call take_type(t)
      if (t == t_none) call error('type expected')
      signature = 4*signature + t
      bytes = 8
      if (t == t_string) bytes = 16
      do i = 1, locals                           ! the arguments before this one stand higher
        local_place(local_name(i)) = local_place(local_name(i)) + bytes
      end do
      call new_local(name, 8 + bytes, t)
      if (.not. is(')')) call expect(',')
      call take(')')
    end do
    call take_type(its_result)
    if (its_result == t_string) call error('a string cannot be a result')
  end subroutine head

  subroutine function_head()                     ! and the way to the end of its body
    integer :: name, signature, its_result, start, depth
    call take_name(name)
    start = token
    call new_function(name, 0, t_none)
    place(name) = start
    call head(signature, its_result)
    size(name) = signature
    type(name) = its_result
    call leave_scope(0)
    call expect('{')
    depth = 1
    do while (depth > 0)
      if (is('{')) depth = depth + 1
      if (is('}')) depth = depth - 1
      if (kind == k_end) call error('} expected')
      call next_token()
    end do
  end subroutine function_head

  subroutine function_body(name)                 ! the space of its variables is known at its end only
    integer, intent(in) :: name
    integer :: signature, label
    call go_to(place(name))
    call head(signature, result_type)
    frame = 0
    call new_label(label)
    call out_number(':l', label)
    call block()
    call out_leave()
    call leave_scope(0)
    call out_name(':f_', name)
    call out_line('push t7')
    call out_line('stack_to t7')
    call out_number('reserve ', frame)
    call out_number('jump l', label)
  end subroutine function_body

  subroutine declaration()
    integer :: name, word
    word = 0
    if (kind == k_name) word = value
    call next_token()
    if (word == w_package) then
      call take_name(name)
    else if (word == w_const) then
      call constants()
    else if (word == w_var) then
      call variables()
    else if (word == w_func) then
      call function_head()
    else
      call error('declaration expected')
    end if
    call expect(';')
  end subroutine declaration

end program g1
