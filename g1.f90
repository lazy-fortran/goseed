! G1: translates to A2 the part of Go in which g2.go is written. Written in the Fortran of F0.
!
! In this Go there are int, bool and string, constants, arrays of int outside of functions, functions with at most one result, if,
! for with a condition or with three parts, return, := = += -= ++ -- and all operators but | ^ &^ and the minus of a single value.
! A string is an argument or a constant. Its bytes are read as int(s[i]). A name inside a function has one meaning at a time.
! Everything else is rejected. Every index, every division and every shift is checked while the program runs.
!
! The translated program: t6 = variables outside of functions, t7 = frame, values in t0, right side of an operator in t1.
! Arguments are pushed from left to right. A string is pushed as its address, then its length.
program g1
  implicit none
  external :: get_byte, put_byte, put_error_byte

  ! The source: the words of the language and the functions of the host, then the program, then a negative number
  integer, parameter :: line_end = 10, quote = 39, source_limit = 1000000
  integer :: source(source_limit), length, at, line      ! at = next character

  integer, parameter :: k_end = 0, k_number = 1, k_name = 2, k_text = 3    ! or the character c + 256, two: c + 256 + 256*d
  integer :: kind, value                         ! the present token. value: number, number of the name, length of the text
  integer :: taken                               ! result of take
  integer, parameter :: text_limit = 1000
  integer :: text(text_limit)

  ! Names. The first ones in the order in which they are entered below
  integer, parameter :: name_limit = 2000
  integer, parameter :: w_package = 1, w_const = 2, w_var = 3, w_func = 4, w_if = 5, w_else = 6, w_for = 7, w_return = 8
  integer, parameter :: w_iota = 9, w_len = 10, w_true = 11, w_false = 12, w_int = 13, w_string = 15
  integer, parameter :: w_get_byte = 16, w_put_byte = 17, w_put_error_byte = 18, w_stop = 19
  integer :: names, name_first(name_limit), name_length(name_limit)

  integer, parameter :: t_none = 0, t_int = 1, t_bool = 2, t_string = 3, t_byte = 4
  integer :: x_type                              ! of the expression. A string: address in t0, length in t1

  ! What a name means outside of functions, and in the present function, where place 0 means nothing
  integer, parameter :: c_constant = 1, c_variable = 2, c_array = 3, c_function = 4
  integer :: class(name_limit)                   ! 0 for an unknown name
  integer :: type(name_limit)                    ! of the variable or of the result
  integer :: place(name_limit)                   ! distance from t6, value of a constant, or where a function starts in the source
  integer :: size(name_limit)                    ! elements of an array, or the arguments of a function, see signature
  integer :: first_line(name_limit)              ! of a function
  integer :: local_place(name_limit)             ! distance from t7
  integer :: local_type(name_limit)
  integer :: locals, local_name(name_limit)

  integer :: globals, frame, labels, result_type, i
  integer, parameter :: line_limit = 20000
  integer :: line_checked(line_limit)            ! 1 if a check of this line can stop the program

  names = 0
  locals = 0
  labels = 0
  length = 0
  globals = 512                                  ! table of operations and memory of the runtime
  call enter('package const var func if else for return iota len true false int bool string ')
  call enter('get_byte put_byte put_error_byte stop ')
  call read_source()
  at = 1
  line = 1
  kind = k_end
  do i = 1, w_stop
    call next_token()
  end do
  call new_function(w_get_byte, 1, t_int)
  call new_function(w_put_byte, 4 + t_int, t_none)
  call new_function(w_put_error_byte, 4 + t_int, t_none)
  call new_function(w_stop, 4 + t_int, t_none)
  kind = k_end
  call next_token()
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
  call out_line(':memory')
  call out_line('copy t5 t0')
  call out_number('set t0 ', globals)
  call out_line('load64 t1 t5 18')
  call out_line('call_address t1')
  call out_line('copy t6 t0')
  call out_line('store64 t5 t6 0')
  call out_line('jump start')
  call write_checks()

contains

  ! ====== Output ======

  subroutine out(s)
    character(len=*), intent(in) :: s
    integer :: i
    do i = 1, len(s)
      call put_byte(ichar(s(i:i)))
    end do
  end subroutine out

  subroutine out_line(s)
    character(len=*), intent(in) :: s
    call out(s)
    call put_byte(line_end)
  end subroutine out_line

  recursive subroutine out_hex(n)                ! 0 or more
    integer, intent(in) :: n
    integer :: digit
    if (n > 15) call out_hex(n/16)
    digit = mod(n, 16)
    if (digit < 10) then
      call put_byte(ichar('0') + digit)
    else
      call put_byte(ichar('a') + digit - 10)
    end if
  end subroutine out_hex

  subroutine out_number(s, n)                    ! an instruction with a number at its end
    character(len=*), intent(in) :: s
    integer, intent(in) :: n
    call out(s)
    call out_hex(n)
    call put_byte(line_end)
  end subroutine out_number

  subroutine out_frame(s, distance)              ! an instruction with a distance from t7, which may be negative
    character(len=*), intent(in) :: s
    integer, intent(in) :: distance
    integer :: shift
    call out(s)
    do shift = 28, 0, -4
      call out_hex(iand(ishft(distance, -shift), 15))
    end do
    call put_byte(line_end)
  end subroutine out_frame

  subroutine out_name(s, name)
    character(len=*), intent(in) :: s
    integer, intent(in) :: name
    integer :: i
    call out(s)
    do i = 1, name_length(name)
      call put_byte(source(name_first(name) + i - 1))
    end do
    call put_byte(line_end)
  end subroutine out_name

  subroutine out_check(s)                        ! a jump out of the program, which then shows the line
    character(len=*), intent(in) :: s
    call out_number(s, line)
    line_checked(line) = 1
  end subroutine out_check

  subroutine write_checks()
    integer :: i
    do i = 1, line_limit
      if (line_checked(i) == 1) then
        call out_number(':c', i)
        call out_number('set t3 ', i)
        call out_line('call x_outside')
      end if
    end do
  end subroutine write_checks

  ! ====== Errors ======

  subroutine error(reason)
    character(len=*), intent(in) :: reason
    integer :: i
    call error_text('line ')
    call error_number(line)
    call error_text(': ')
    call error_text(reason)
    if (kind == k_name) then
      call error_text(', near: ')
      do i = 1, name_length(value)
        call put_error_byte(source(name_first(value) + i - 1))
      end do
    end if
    call put_error_byte(line_end)
    stop 1
  end subroutine error

  subroutine error_text(s)
    character(len=*), intent(in) :: s
    integer :: i
    do i = 1, len(s)
      call put_error_byte(ichar(s(i:i)))
    end do
  end subroutine error_text

  recursive subroutine error_number(n)
    integer, intent(in) :: n
    if (n > 9) call error_number(n/10)
    call put_error_byte(ichar('0') + mod(n, 10))
  end subroutine error_number

  subroutine limit(n, most)
    integer, intent(in) :: n, most
    if (n > most) call error('program too large')
  end subroutine limit

  ! ====== Tokens ======

  subroutine add_source(c)
    integer, intent(in) :: c
    length = length + 1
    call limit(length, source_limit - 2)
    source(length) = c
  end subroutine add_source

  subroutine enter(s)
    character(len=*), intent(in) :: s
    integer :: i
    do i = 1, len(s)
      call add_source(ichar(s(i:i)))
    end do
  end subroutine enter

  subroutine read_source()
    integer :: c
    call get_byte(c)
    do while (c >= 0)
      call add_source(c)
      call get_byte(c)
    end do
    source(length + 1) = -1
    source(length + 2) = -1
  end subroutine read_source

  function is_digit(c) result(r)
    integer, intent(in) :: c
    integer :: r
    r = 0
    if (c >= ichar('0') .and. c <= ichar('9')) r = 1
  end function is_digit

  function is_letter(c) result(r)
    integer, intent(in) :: c
    integer :: r
    r = 0
    if (c >= ichar('a') .and. c <= ichar('z') .or. c >= ichar('A') .and. c <= ichar('Z') .or. c == ichar('_')) r = 1
  end function is_letter

  subroutine find_name(first)                    ! value = number of the name from first to at - 1, a new one if unknown
    integer, intent(in) :: first
    integer :: i
    value = 1
    do while (value <= names)
      if (name_length(value) == at - first) then
        do i = 1, at - first
          if (source(name_first(value) + i - 1) /= source(first + i - 1)) exit
        end do
        if (i > at - first) return
      end if
      value = value + 1
    end do
    names = names + 1
    call limit(names, name_limit)
    name_first(names) = first
    name_length(names) = at - first
    class(names) = 0
    local_place(names) = 0
  end subroutine find_name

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

  function ends_statement() result(r)            ! 1 if a line that ends with this token ends a statement
    integer :: r
    r = 0
    if (kind == k_number .or. kind == k_text .or. is(')') == 1 .or. is(']') == 1 .or. is('}') == 1) r = 1
    if (is('++') == 1 .or. is('--') == 1 .or. kind == k_name .and. value >= w_return) r = 1
  end function ends_statement

  subroutine next_token()
    integer :: c, d, first, ends
    ends = ends_statement()
    c = source(at)
    do while (c == ichar(' ') .or. c == 9 .or. c == line_end .or. c == ichar('/') .and. source(at + 1) == ichar('/'))
      if (c == ichar('/')) then
        do while (source(at) /= line_end .and. source(at) >= 0)
          at = at + 1
        end do
      else
        at = at + 1
        if (c == line_end) then
          line = line + 1
          call limit(line, line_limit)
          kind = ichar(';') + 256
          if (ends == 1) return
        end if
      end if
      c = source(at)
    end do
    kind = k_end
    value = 0
    if (c < 0) return
    first = at
    if (is_digit(c) == 1) then
      kind = k_number
      do while (is_digit(source(at)) == 1)
        if (value > (2147483647 - (source(at) - ichar('0')))/10) call error('number too large')
        value = 10*value + (source(at) - ichar('0'))
        at = at + 1
      end do
      if (is_letter(source(at)) == 1 .or. source(first) == ichar('0') .and. at > first + 1) call error('unknown number')
      return
    end if
    if (is_letter(c) == 1) then
      kind = k_name
      do while (is_letter(source(at)) == 1 .or. is_digit(source(at)) == 1)
        at = at + 1
      end do
      call find_name(first)
      return
    end if
    at = at + 1
    if (c == quote) then
      kind = k_number
      call character_in_quotes(value)
      if (source(at) /= quote) call error('quote missing')
      at = at + 1
    else if (c == ichar('"')) then
      kind = k_text
      do while (source(at) /= ichar('"'))
        value = value + 1
        call limit(value, text_limit)
        call character_in_quotes(d)
        text(value) = d
      end do
      at = at + 1
    else
      kind = c + 256
      d = source(at)
      if (d == ichar('=') .and. (c == ichar('=') .or. c == ichar('!') .or. c == ichar('<') .or. c == ichar('>') &
        .or. c == ichar(':') .or. c == ichar('+') .or. c == ichar('-')) &
        .or. d == c .and. (c == ichar('&') .or. c == ichar('|') .or. c == ichar('<') .or. c == ichar('>') &
        .or. c == ichar('+') .or. c == ichar('-'))) then
        kind = kind + 256*d
        at = at + 1
      end if
    end if
  end subroutine next_token

  function is(s) result(r)                       ! 1 if this symbol of one or two characters stands here
    character(len=*), intent(in) :: s
    integer :: r, wanted
    wanted = ichar(s(1:1)) + 256
    if (len(s) == 2) wanted = wanted + 256*ichar(s(len(s):len(s)))
    r = 0
    if (kind == wanted) r = 1
  end function is

  function is_word(word) result(r)
    integer, intent(in) :: word
    integer :: r
    r = 0
    if (kind == k_name .and. value == word) r = 1
  end function is_word

  subroutine take(s)                             ! taken = 1 if this symbol stood here
    character(len=*), intent(in) :: s
    taken = is(s)
    if (taken == 1) call next_token()
  end subroutine take

  subroutine expect(s)
    character(len=*), intent(in) :: s
    call take(s)
    if (taken == 1) return
    call error_text('missing: ')
    call error_text(s)
    call error_text('  ')
    call error('syntax')
  end subroutine expect

  subroutine take_name(name)                     ! a name that is no word of the language
    integer, intent(out) :: name
    if (kind /= k_name .or. value <= w_string) call error('name expected')
    name = value
    call next_token()
  end subroutine take_name

  subroutine take_word(word)                     ! taken = 1 if this word of the language stood here
    integer, intent(in) :: word
    taken = is_word(word)
    if (taken == 1) call next_token()
  end subroutine take_word

  ! ====== Expressions ======

  subroutine new_label(label)
    integer, intent(out) :: label
    labels = labels + 1
    label = labels
  end subroutine new_label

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

  subroutine text_constant()                     ! its bytes stand between the instructions
    integer :: label, i
    call new_label(label)
    call out_number('jump l', label)
    call out_number(':d', label)
    do i = 1, value
      call out_hex(text(i)/16)
      call out_hex(mod(text(i), 16))
      call out_line(' ')
    end do
    call out_number(':l', label)
    call out_number('address t0 d', label)
    call out_number('set t1 ', value)
    x_type = t_string
    call next_token()
  end subroutine text_constant

  recursive subroutine element(name)             ! the address of name[index] in t0, x_type = type of the element
    integer, intent(in) :: name
    call expect('[')
    call expression(t_int)
    call expect(']')
    if (local_place(name) /= 0) then
      if (local_type(name) /= t_string) call error('no array')
      call out_frame('load64 t1 t7 ', local_place(name) - 8)
      call out_check('jump_outside t0 t1 c')
      call out_frame('load64 t1 t7 ', local_place(name))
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
    do while (taken == 0)
      if (signature > 250000000) call error('too many arguments')
      call binary(1)
      call out_line('push t0')
      bytes = bytes + 8
      if (x_type == t_string) then
        call out_line('push t1')
        bytes = bytes + 8
      end if
      signature = 4*signature + x_type
      if (is(')') == 0) call expect(',')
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
      call out_frame('load64 t0 t7 ', local_place(name))
      x_type = local_type(name)
      if (x_type == t_string) call out_frame('load64 t1 t7 ', local_place(name) - 8)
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
      call text_constant()
    else if (is('(') == 1) then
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
      if (is('(') == 1) then
        call arguments(name)
      else if (is('[') == 1) then
        call element(name)
        if (x_type == t_byte) call out_line('load8 t0 t0 0')
        if (x_type == t_int) call out_line('load64 t0 t0 0')
      else
        call variable(name)
      end if
    end if
  end subroutine primary

  subroutine equals_zero()                       ! 1 for 0, 0 for everything else
    call out_line('set t1 0')
    call out_line('equal t0 t1')
  end subroutine equals_zero

  recursive subroutine unary()
    if (is('!') == 1) then
      call next_token()
      call unary()
      call needs(t_bool)
      call equals_zero()
    else
      call primary()
    end if
  end subroutine unary

  function level() result(r)                     ! of the operator that stands here, 0 if there is none
    integer :: r
    r = 0
    if (is('||') == 1) r = 1
    if (is('&&') == 1) r = 2
    if (is('==') == 1 .or. is('!=') == 1) r = 3
    if (is('<') == 1 .or. is('>') == 1 .or. is('<=') == 1 .or. is('>=') == 1) r = 3
    if (is('+') == 1 .or. is('-') == 1) r = 4
    if (is('*') == 1 .or. is('/') == 1 .or. is('%') == 1) r = 5
    if (is('&') == 1 .or. is('<<') == 1 .or. is('>>') == 1) r = 5
  end function level

  subroutine operation(operator)                 ! t0 = t0 operator t1
    integer, intent(in) :: operator
    integer :: c, d
    c = mod(operator, 256)
    d = operator/256 - 1                         ! the second character, 0 if there is none
    if (c == ichar('/') .or. c == ichar('%')) call out_check('jump_is t1 0 c')
    if (d == c .and. (c == ichar('<') .or. c == ichar('>'))) then
      call out_line('set t2 40')                 ! a shift by 64 bits or more is no single instruction
      call out_check('jump_outside t1 t2 c')
    end if
    if (c == ichar('*')) call out_line('multiply t0 t1')
    if (c == ichar('/')) call out_line('divide t0 t1')
    if (c == ichar('%')) call out_line('remainder t0 t1')
    if (c == ichar('+')) call out_line('add t0 t1')
    if (c == ichar('-')) call out_line('subtract t0 t1')
    if (c == ichar('&')) call out_line('and t0 t1')
    if (c == ichar('<') .and. d == c) call out_line('shift_left t0 t1')
    if (c == ichar('>') .and. d == c) then       ! shift_right fills with zeros, so a negative number is inverted before and after
      call out_line('set t2 0')
      call out_line('copy t3 t0')
      call out_line('less t3 t2')
      call out_line('subtract t2 t3')
      call out_line('xor t0 t2')
      call out_line('shift_right t0 t1')
      call out_line('xor t0 t2')
    end if
    if (c == ichar('=') .or. c == ichar('!')) call out_line('equal t0 t1')
    if (c == ichar('!') .or. c == ichar('>') .and. d == ichar('=')) then
      if (c == ichar('>')) call out_line('less t0 t1')
      call equals_zero()
    end if
    if (c == ichar('<') .and. d == 0) call out_line('less t0 t1')
    if (c == ichar('<') .and. d == ichar('=')) call out_line('less_equal t0 t1')
    if (c == ichar('>') .and. d == 0) then
      call out_line('less_equal t0 t1')
      call equals_zero()
    end if
  end subroutine operation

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
        call operation(operator)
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
    if (is(':=') == 1) then
      call next_token()
      call binary(1)
      if (x_type /= t_int .and. x_type /= t_bool) call error('a single value expected')
      frame = frame + 8
      call new_local(name, -frame, x_type)
    else
      call variable(name)
      wanted = x_type
      if (wanted == t_string .or. local_place(name) == 0 .and. class(name) /= c_variable) call error('no variable on the left')
      if (is('=') == 1) then
        call next_token()
        call expression(wanted)
      else
        if (is('+=') == 0 .and. is('-=') == 0 .and. is('++') == 0 .and. is('--') == 0) call error('assignment expected')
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
        call operation(mod(operator, 256) + 256)
      end if
    end if
    if (local_place(name) /= 0) then
      call out_frame('store64 t0 t7 ', local_place(name))
    else
      call out_number('store64 t0 t6 ', place(name))
    end if
  end subroutine assignment

  recursive subroutine simple_statement()        ! a call or an assignment
    integer :: name
    call take_name(name)
    if (is('(') == 1) then
      call arguments(name)
    else if (is('[') == 1) then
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
    if (taken == 1) then
      call take_word(w_if)
      if (taken == 1) then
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
    if (kind == k_name .and. source(at) == ichar(' ') .and. source(at + 1) == ichar(':')) then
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

  subroutine leave()                             ! the present function
    call out_line('stack_from t7')
    call out_line('pop t7')
    call out_line('return')
  end subroutine leave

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
      call leave()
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
    do while (taken == 0)
      call statement()
      if (is('}') == 0) call expect(';')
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
    integer :: name, n, count, counting
    count = 0
    counting = 0
    call expect('(')
    call take(')')
    do while (taken == 0)
      call take_name(name)
      call take('=')
      if (taken == 1) then
        counting = is_word(w_iota)
        if (counting == 0) call constant(n)
        if (counting == 1) call next_token()
      else if (counting == 0) then
        call error('value expected')
      end if
      if (counting == 1) n = count
      call new_global(name, c_constant, n)
      count = count + 1
      call expect(';')
      call take(')')
    end do
  end subroutine constants

  subroutine variables()                         ! outside of functions
    integer :: name, elements, t, i
    locals = 0
    taken = 1
    do while (taken == 1)                        ! the names wait for their type
      call take_name(name)
      locals = locals + 1
      call limit(locals, name_limit)
      local_name(locals) = name
      call take(',')
    end do
    elements = 0
    call take('[')
    if (taken == 1) then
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
    do while (taken == 0)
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
      if (is(')') == 0) call expect(',')
      call take(')')
    end do
    call take_type(its_result)
    if (its_result == t_string) call error('a string cannot be a result')
  end subroutine head

  subroutine function_head()                     ! and the way to the end of its body
    integer :: name, signature, its_result, start, depth
    call take_name(name)
    start = at                                   ! behind the parenthesis
    call new_function(name, 0, t_none)
    place(name) = start
    first_line(name) = line
    call head(signature, its_result)
    size(name) = signature
    type(name) = its_result
    call leave_scope(0)
    call expect('{')
    depth = 1
    do while (depth > 0)
      if (is('{') == 1) depth = depth + 1
      if (is('}') == 1) depth = depth - 1
      if (kind == k_end) call error('} expected')
      call next_token()
    end do
  end subroutine function_head

  subroutine function_body(name)                 ! the space of its variables is known at its end only
    integer, intent(in) :: name
    integer :: signature, label
    at = place(name)
    line = first_line(name)
    kind = ichar('(') + 256
    call head(signature, result_type)
    frame = 0
    call new_label(label)
    call out_number(':l', label)
    call block()
    call leave()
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
